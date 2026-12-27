// Package tree builds the CLI's command tree from the generated commands: the commands people type
// (with their own names, argument order, and names accepted where the API takes an id), and the
// previous names, kept working as hidden aliases.
package tree

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Lookup turns a name into an id by listing a resource.
type Lookup struct {
	Noun       string            // what is looked up, for messages: "data source"
	Path       string            // the list route, relative to the base URL: "/datasources"
	Query      map[string]string // added to the list request, such as a page size
	ID         string            // the id field of each item
	NameFields []string          // the fields a name may match, in order
	IDPattern  string            // a value matching this is taken as an id without a lookup
	List       string            // the command that lists them, for messages: "meibel datasources list"
}

// Arg is one positional argument of a command: where it goes in the generated command's
// arguments, and the lookup that turns a name into an id, if any.
type Arg struct {
	Target int
	Lookup *Lookup
}

// BodyFlag is a flag that sets one field of the generated command's JSON request body (its
// --data), so a common field needs no JSON on the command line.
type BodyFlag struct {
	Name  string // the flag: "deployment"
	Field string // the body field: "deployment"
	Kind  string // string, int, number, bool or strings
	Usage string
}

// Spec describes a command built on a generated one.
type Spec struct {
	Use     string // "files DATASOURCE"
	Short   string
	Long    string
	Example string
	Aliases []string
	GroupID string // help section, for a top-level command
	Args    []Arg
	Body    []BodyFlag
	Columns []string // table columns a list shows by default
}

// OnRun, when set, is called with a command's Spec before its generated command runs, so output
// can use the Spec's columns and wording.
var OnRun func(Spec)

var (
	baseURL string
	headers = map[string]string{}
	httpc   = &http.Client{Timeout: 60 * time.Second}
)

// Configure sets the API the lookups call. The root command calls it once its configuration is
// read.
func Configure(base string, h map[string]string) {
	baseURL = strings.TrimSuffix(base, "/")
	headers = h
}

// Wrap makes a command that runs target: it has its own name, help and argument order, shares
// target's flags, and resolves names to ids before target runs.
func Wrap(target *cobra.Command, s Spec) *cobra.Command {
	c := &cobra.Command{
		Use:     s.Use,
		Short:   s.Short,
		Long:    s.Long,
		Example: s.Example,
		Aliases: s.Aliases,
		GroupID: s.GroupID,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == len(s.Args) {
				return nil
			}
			want := strings.Fields(s.Use)[1:]
			switch {
			case len(want) == 0:
				return fmt.Errorf("%s takes no arguments; got %q.\nUsage: %s", cmd.CommandPath(), strings.Join(args, " "), cmd.UseLine())
			case len(args) < len(want):
				return fmt.Errorf("%s needs %s.\nUsage: %s", cmd.CommandPath(), strings.Join(want[len(args):], " and "), cmd.UseLine())
			default:
				return fmt.Errorf("%s takes %d argument(s) (%s); got %d. Quote a name with spaces.\nUsage: %s",
					cmd.CommandPath(), len(want), strings.Join(want, " "), len(args), cmd.UseLine())
			}
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			targetArgs := make([]string, len(s.Args))
			for i, a := range s.Args {
				v := args[i]
				if a.Lookup != nil {
					id, err := a.Lookup.Resolve(cmd.Context(), v)
					if err != nil {
						return err
					}
					v = id
				}
				targetArgs[a.Target] = v
			}
			if err := fillBody(cmd, s.Body); err != nil {
				return err
			}
			if OnRun != nil {
				OnRun(s)
			}
			return run(target, cmd, targetArgs)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) >= len(s.Args) || s.Args[len(args)].Lookup == nil {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			names, _ := s.Args[len(args)].Lookup.Names(cmd.Context())
			return names, cobra.ShellCompDirectiveNoFileComp
		},
	}
	c.Flags().AddFlagSet(target.Flags())
	for _, f := range s.Body {
		switch f.Kind {
		case "int":
			c.Flags().Int64(f.Name, 0, f.Usage)
		case "number":
			c.Flags().Float64(f.Name, 0, f.Usage)
		case "bool":
			c.Flags().Bool(f.Name, false, f.Usage)
		case "strings":
			c.Flags().StringSlice(f.Name, nil, f.Usage)
		default:
			c.Flags().String(f.Name, "", f.Usage)
		}
	}
	return c
}

// fillBody writes the body flags that were set into --data, over any JSON already given there.
func fillBody(cmd *cobra.Command, flags []BodyFlag) error {
	body := map[string]any{}
	set := false
	for _, f := range flags {
		if !cmd.Flags().Changed(f.Name) {
			continue
		}
		set = true
		var v any
		switch f.Kind {
		case "int":
			v, _ = cmd.Flags().GetInt64(f.Name)
		case "number":
			v, _ = cmd.Flags().GetFloat64(f.Name)
		case "bool":
			v, _ = cmd.Flags().GetBool(f.Name)
		case "strings":
			v, _ = cmd.Flags().GetStringSlice(f.Name)
		default:
			v, _ = cmd.Flags().GetString(f.Name)
		}
		body[f.Field] = v
	}
	if !set {
		return nil
	}
	data := cmd.Flags().Lookup("data")
	if data == nil {
		return fmt.Errorf("%s can't take body flags: it has no --data", cmd.CommandPath())
	}
	if given := data.Value.String(); given != "" {
		var base map[string]any
		if err := json.Unmarshal([]byte(given), &base); err != nil {
			return fmt.Errorf("--data is not a JSON object: %w", err)
		}
		for k, v := range body {
			base[k] = v
		}
		body = base
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return cmd.Flags().Set("data", string(b))
}

// Alias keeps a previous command name working at path (the names of its parent commands under
// root): it runs target with the same arguments, is left out of help, and says what to use now.
// Parent commands missing at path are added, hidden.
func Alias(root *cobra.Command, path []string, target *cobra.Command, now string) {
	parent := root
	for _, name := range path[:len(path)-1] {
		parent = child(parent, name)
	}
	leaf := path[len(path)-1]
	if existing := find(parent, leaf); existing != nil {
		return // the name is in use: the new tree wins
	}
	c := &cobra.Command{
		Use:        leaf + strings.TrimPrefix(target.Use, target.Name()),
		Short:      target.Short,
		Long:       target.Long,
		Args:       target.Args,
		Deprecated: fmt.Sprintf("use %q instead.", now),
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(target, cmd, args)
		},
	}
	c.Flags().AddFlagSet(target.Flags())
	parent.AddCommand(c)
}

// UnknownSubcommand is the RunE of a command that only holds others. Without it, cobra answers a
// mistyped subcommand ("meibel datasources get") with the group's help and exit status 0.
func UnknownSubcommand(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}
	if cmd.SuggestionsMinimumDistance <= 0 {
		cmd.SuggestionsMinimumDistance = 2 // cobra sets this only on the root
	}
	msg := fmt.Sprintf("unknown command %q for %q", args[0], cmd.CommandPath())
	if s := cmd.SuggestionsFor(args[0]); len(s) > 0 {
		msg += "\nDid you mean " + strings.Join(s, " or ") + "?"
	}
	return fmt.Errorf("%s\nRun `%s --help` for its commands.", msg, cmd.CommandPath())
}

func run(target, cmd *cobra.Command, args []string) error {
	if target.RunE != nil {
		return target.RunE(cmd, args)
	}
	if target.Run != nil {
		target.Run(cmd, args)
	}
	return nil
}

func child(parent *cobra.Command, name string) *cobra.Command {
	if c := find(parent, name); c != nil {
		return c
	}
	c := &cobra.Command{Use: name, Hidden: true, RunE: UnknownSubcommand}
	parent.AddCommand(c)
	return c
}

func find(parent *cobra.Command, name string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name || c.HasAlias(name) {
			return c
		}
	}
	return nil
}

// Resolve returns the id for value: value itself when it is an id, else the id of the one item
// whose name matches, ignoring case.
func (l *Lookup) Resolve(ctx context.Context, value string) (string, error) {
	if l.IDPattern != "" {
		if ok, _ := regexp.MatchString(l.IDPattern, value); ok {
			return value, nil
		}
	}
	items, err := l.items(ctx)
	if err != nil {
		return "", fmt.Errorf("can't look up %s %q: %w", l.Noun, value, err)
	}
	var matches []string
	for _, it := range items {
		if str(it[l.ID]) == value {
			return value, nil
		}
	}
	for _, it := range items {
		for _, f := range l.NameFields {
			if n := str(it[f]); n != "" && strings.EqualFold(n, value) {
				matches = append(matches, str(it[l.ID]))
				break
			}
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		// A value that is another field of one item (an agent's version id, say) names that item
		// the wrong way: say which id to use.
		for _, it := range items {
			for k, v := range it {
				if k != l.ID && str(v) == value && looksLikeID(value) {
					return "", fmt.Errorf("%s %q is addressed by its %s, %s; %q is its %s", l.Noun, itemName(it, l.NameFields), l.ID, str(it[l.ID]), value, k)
				}
			}
		}
		msg := fmt.Sprintf("no %s is named %q", l.Noun, value)
		if looksLikeID(value) {
			msg = fmt.Sprintf("no %s has the id or name %q", l.Noun, value)
		}
		if l.List != "" {
			msg += fmt.Sprintf("; `%s` lists them", l.List)
		}
		return "", fmt.Errorf("%s", msg)
	default:
		return "", fmt.Errorf("%d %ss are named %q; use an id: %s", len(matches), l.Noun, value, strings.Join(matches, ", "))
	}
}

// Names lists the names, for shell completion.
func (l *Lookup) Names(ctx context.Context) ([]string, error) {
	items, err := l.items(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, it := range items {
		for _, f := range l.NameFields {
			if n := str(it[f]); n != "" {
				out = append(out, n)
				break
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

func (l *Lookup) items(ctx context.Context) ([]map[string]any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	q := url.Values{}
	for k, v := range l.Query {
		q.Set(k, v)
	}
	u := baseURL + l.Path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if resp.StatusCode >= 300 {
		var e struct {
			Detail any `json:"detail"`
		}
		if json.Unmarshal(data, &e) == nil && e.Detail != nil {
			return nil, fmt.Errorf("%d: %v", resp.StatusCode, e.Detail)
		}
		return nil, fmt.Errorf("%d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return itemsOf(data)
}

// itemsOf finds the list in a list response: the response itself when it is an array, else its
// first field that is an array of objects ("data", "datasources", …).
func itemsOf(data []byte) ([]map[string]any, error) {
	var arr []map[string]any
	if json.Unmarshal(data, &arr) == nil {
		return arr, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, fmt.Errorf("unexpected reply")
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if json.Unmarshal(obj[k], &arr) == nil && arr != nil {
			return arr, nil
		}
	}
	return nil, nil
}

func str(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%v", t)
	}
	return ""
}

var idLike = regexp.MustCompile(`^([a-z]{2,4}_[A-Za-z0-9]{8,}|[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})$`)

// looksLikeID reports whether value has the shape of an id (a UUID, or a prefixed id such as
// ds_8f2kQ1aB) rather than of a name.
func looksLikeID(value string) bool { return idLike.MatchString(value) }

func itemName(it map[string]any, fields []string) string {
	for _, f := range fields {
		if n := str(it[f]); n != "" {
			return n
		}
	}
	return "?"
}
