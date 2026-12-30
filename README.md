# cel

## NAME

cel - command execution loop

## SYNOPSIS

```sh
cel < bindings
```

## DESCRIPTION

`cel` maps key sequences to shell commands.

These mappings, called *bindings*, are provided through standard input. `cel` reads key presses from the controlling terminal. When a key sequence matches a binding, `cel` immediately runs its command in a fresh shell process and waits for it to finish before reading more keys.

Commands share data through a single buffer called the *cell*. The cell is the session's only mutable state.

The goal of `cel` is to combine the ergonomics of a dedicated terminal interface with the flexibility of the shell. The shell defines the command language, standard streams provide the data interface, and the user determines the control flow.

## BINDINGS

Specify one binding per line. Blank lines and lines beginning with `#` are ignored.

```text
[redirection]keys: command
```

The first colon separates the key sequence from the command. Everything following the colon is passed verbatim to the shell.

Key sequences are case-sensitive and consist of one or more printable Unicode characters encoded in UTF-8. Whitespace is not allowed. The characters `#`, `:`, `<`, and `>` are reserved.

Bindings may be specified in any order. Key sequences must be unique, and no key sequence may be a prefix of another.

All bindings are read and validated before the session begins.

## REDIRECTION

The cell starts empty and persists for the duration of the session. It stores arbitrary bytes unchanged.

Prefix a key sequence with a redirection operator to read from or write to the cell. The operator is not part of the key sequence.

Binding | Standard input | Standard output
--- | --- | ---
`k: command` | Controlling terminal | `cel`'s standard output
`<k: command` | Cell | `cel`'s standard output
`>k: command` | Controlling terminal | Cell
`<>k: command` | Cell | Cell

Commands always inherit `cel`'s standard error.

Reading the cell leaves it unchanged, while writing replaces its contents only when the command completes successfully.

## INTERACTION

While `cel` is awaiting input, unrecognized key sequences are discarded. `Ctrl-C` clears the current key sequence and `Ctrl-D` exits the session.

Commands have direct access to the controlling terminal. The terminal is restored to its initial state before each command and when the session ends.

## EXAMPLE

A directory navigator using `fd` and `fzf`. The cell holds the path of the selected directory.

```text
>.: pwd
>~: echo "$HOME"

<>d: fd --type directory --max-depth 1 --search-path "$(cat)" | fzf
<>D: fd --type directory --search-path "$(cat)" | fzf
<>u: dirname "$(cat)"

<l: ls -lah "$(cat)"
<s: cd "$(cat)" && "$SHELL" </dev/tty
```

## ENVIRONMENT

**`SHELL`**: The shell used to execute commands. Must support `-c`. Defaults to `/bin/sh` if unset.

## EXIT STATUS

Status | Meaning
--- | ---
`0` | The session terminated normally.
`1` | An error prevented the session from starting or continuing.

An unsuccessful command does not terminate the session.
