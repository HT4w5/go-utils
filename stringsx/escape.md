# Escape Sequences

## Single-Quoted Strings

| Sequence | Result | Description |
|----------|--------|-------------|
| `''`     | `'`    | Single quote |


## Double-Quoted Strings

`\` begins an escape sequence.

### Single-Character Escapes

| Sequence | Result    | Description |
|----------|-----------|-------------|
| `\"`     | `"`    | Double quote |
| `\\`     | `\`    | Backslash |
| `\/`     | `/`    | Forward slash |
| `\ `     | ` `    | Space |
| `\t` (via `\x09`) | TAB | Horizontal tab (literal) |
| `\0`     | `\x00`    | Null character |
| `\a`     | `\x07`    | Alert / Bell |
| `\b`     | `\x08`    | Backspace |
| `\t`     | `\x09`    | Horizontal tab |
| `\n`     | `\x0a`    | Line feed / Newline |
| `\v`     | `\x0b`    | Vertical tab |
| `\f`     | `\x0c`    | Form feed |
| `\r`     | `\x0d`    | Carriage return |
| `\e`     | `\x1b`    | Escape |
| `\N`     | `\x85`    | Next line (NEL, Unicode U+0085) |
| `\_`     | `\xa0`    | Non-breaking space (Unicode U+00A0) |
| `\L`     | `\u2028`  | Line separator (Unicode U+2028) |
| `\P`     | `\u2029`  | Paragraph separator (Unicode U+2029) |

### Unicode Escapes

| Sequence      | Digits | Example     | Result |
|---------------|--------|-------------|--------|
| `\xHH`        | 2 hex  | `\x41`      | `A` (U+0041) |
| `\uHHHH`      | 4 hex  | `\u00e9`    | `é` (U+00E9) |
| `\UHHHHHHHH`  | 8 hex  | `\U0001f600` | 😀 (U+1F600) |
