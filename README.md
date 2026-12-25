# Meibel CLI

Load files into [Meibel](https://meibel.ai), run agents, and manage your project from the terminal.

## Install

```bash
brew install meibel-ai/tap/meibel
```

Or with Go:

```bash
go install github.com/meibel-ai/meibel-cli@latest
```

## Set up

```bash
meibel config init          # asks for your API key and saves it in ~/.meibel/config.yaml
```

Or set `MEIBEL_API_KEY` in the environment.

## Use

```bash
# Load a folder into a data source, sending only what is new
meibel datasources load ./contracts --into Contracts --create

# See how reading and indexing are going, and which files failed
meibel datasources status Contracts
meibel datasources files Contracts --stage-status failed

# Ask an agent, and follow up in the same session
meibel agents ask "Contract reviewer" "What are the renewal dates in the Q3 MSAs?"
meibel agents ask "Contract reviewer" "And the notice periods?" --session <id>

# Run a batch and read its results
meibel batches run "Renewal dates"
meibel batches rows <run-id>
```

Names work wherever an id does. `--json` prints JSON for scripts, and `meibel <command> --help`
explains each command.

## Commands

```
Data     datasources   list · show · create · update · delete · load · files · search · status · index · runs · uploads
         documents     parse · transform · status · result
         integrations  list · show
Agents   agents        list · show · create · update · delete · ask
                       sessions list|create · versions list|show|restore
                       deployments list|show|create|update|delete|history
         sessions      show · messages · answers
         batches       list · show · create · update · delete · run · runs · status · rows · retry · cancel
         schemas       list · show · create · update · delete
         policies      list · show · create · update · delete
Setup    config · version · completion
More     api           every API operation, named as in the API reference
```

Commands from 2.1 and earlier (such as `meibel datasources data-elements list <id>`) still work,
and say what to use now.

## Documentation

- [API reference](https://docs.meibel.ai/api-reference/overview)
- [CLI guide](https://docs.meibel.ai/sdk/cli)

## License

MIT
