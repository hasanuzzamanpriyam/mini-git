# mini-git

A simple subset of `git` made with Go to understand the internal mechanism of git. This implements the bare minimum required to initialize an empty git repository, add new files to index, commit changes and push to remote.

This is supposed to be for educational purposes and in no way should be used as an alternative to the original `git`.

> Works on Windows, Linux, and macOS (the index handling was made cross-platform).

## Installation

Make sure you have Go installed. Then clone this repository:

```bash
git clone https://github.com/hasanuzzamanpriyam/mini-git.git
cd mini-git
go build -o mini-git .
```

To check successful installation:

```bash
./mini-git version
# mini-git version 0.0.1
```

## Available Commands

```
start a working area
   init      Create an empty Git repository or reinitialize an existing one

work on the current change
   add       Add file contents to the index

examine the history and state
   status    Show the working tree status
   cat-file  Provide content for repository objects
   ls-files  Show information about files in the index

grow, mark and tweak your current history
   commit    Record changes with a message

collaborate
   push      Update remote refs along with associated objects

other utils
   version   Display version information
```

## Usage Example

```bash
mini-git init
echo "hello" > hello.txt
mini-git add hello.txt
mini-git commit "first commit"
mini-git log
```

## Credentials

`commit` and `push` read credentials from environment variables:

```
GOGIT_USERNAME=name
GOGIT_EMAIL=email
GOGIT_PASSWORD=password
```

## References

- [git-scm](https://git-scm.com/)
- [pygit](https://benhoyt.com/writings/pygit/)

## License

This project is for educational purposes only.
