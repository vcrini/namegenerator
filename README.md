# namegenerator

Go package for generating random NPC (Non-Player Character) names for RPG applications.

## Features

- Random name generation from first/last name lists
- Load custom name lists from YAML files, with built-in fallback defaults
- Unique name generation that avoids duplicates within an existing set
- TUI integration via [tview](https://github.com/rivo/tview): binds Ctrl+N to auto-fill a name field

## Installation

```bash
go get github.com/vcrini/namegenerator
```

## Usage

### Basic random name

```go
lists := namegenerator.DefaultNameLists()
name := namegenerator.RandomPNGName(lists)
fmt.Println(name) // e.g. "Dahlia Hartley"
```

### Load names from a YAML file

```go
lists, err := namegenerator.LoadNameLists(os.ReadFile, "names.yml")
if err != nil {
    // falls back to DefaultNameLists automatically
}
name := namegenerator.RandomPNGName(lists)
```

The YAML file must have this structure:

```yaml
first:
  - Alice
  - Bob
last:
  - Smith
  - Jones
```

If the file cannot be read or the `first` list is empty, `LoadNameLists` falls back to `DefaultNameLists`.

### Unique name generation

```go
existing := []string{"Aria Storm", "Brom Wind"}
name := namegenerator.UniqueRandomPNGName(existing, lists)
// guaranteed not to be in existing
```

### TUI integration (tview)

```go
field := tview.NewInputField().SetLabel("Name")
namegenerator.BindRandomNameInput(field, func() string {
    return namegenerator.RandomPNGName(lists)
})
```

This adds a `(^N)` hint to the field label and generates a new random name each time the user presses **Ctrl+N**.

## API

| Function | Description |
|---|---|
| `DefaultNameLists() NameLists` | Returns the built-in first/last name lists |
| `LoadNameLists(readFn, path) (NameLists, error)` | Loads name lists from a YAML file |
| `RandomPNGName(lists) string` | Returns a random `"First Last"` name |
| `UniqueRandomPNGName(existing, lists) string` | Returns a random name not present in `existing` |
| `CapitalizeWord(s) string` | Uppercases the first letter of a string |
| `BindRandomNameInput(field, generate)` | Binds Ctrl+N name generation to a tview InputField |

## Requirements

- Go 1.24+
- [tview](https://github.com/rivo/tview) and [tcell](https://github.com/gdamore/tcell) (for TUI integration)
- [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3) (for YAML loading)

## License

See [LICENSE](LICENSE).
