---
title: wil-repl
section: 1
header: user manual
footer: version 0.0.2 1853b65
date: 2026-12-29
author: R. S. Doiel
---

# NAME

wil-repl - type wil and see what it gives, one input at a time

# SYNOPSIS

wil repl

# DESCRIPTION

**repl** takes the whole terminal: the output above and one line for input
below. Enter evaluates the input and shows its value. Definitions stay for the
next input, and every built-in form and module is there. A person's own modules
cannot be loaded yet.

Enter continues an input with an unclosed parenthesis or string; the line
break shows as a return sign on the input line.

Ctrl+C stops a running input, and what was defined stays. It does not stop a Go
function or a single long primitive. There is no pause.

A program's standard input is empty here, so (read) gives end of file.
(Os.exit CODE) leaves, as does Ctrl+D on an empty input line.

Shift+Tab moves between the input line and the output, PgUp and PgDn scroll,
and dragging over output selects it. Double click a word to run or copy it.

# EXIT STATUS

0
: the person left, or an input called (Os.exit 0)

any code from 0 to 255
: an input called (Os.exit CODE)

2
: the command line is wrong

70
: the session could not be started

74
: standard input or output is not a terminal, or the terminal failed

# SEE ALSO

wil(1), wil-run(1)
