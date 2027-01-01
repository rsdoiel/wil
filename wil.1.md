---
title: wil
section: 1
header: user manual
footer: version 0.0.2 1853b65
date: 2026-12-29
author: R. S. Doiel
---

# NAME

wil - compile and run a WAT Implemented Lisp program

# SYNOPSIS

wil FILE.wil

wil compile Name.wil

wil build [-o DIR] Name.wil

wil run Name [ARG ...]

wil repl

wil test [-v] [-run PATTERN] [-timeout DURATION] [PATH ...]

wil vet [PATH ...]

wil fmt [-list] [-d] [PATH ...]

wil help [index | TOPIC]

wil version

wil license

wil -h | -v | -l

# DESCRIPTION

Compiles FILE.wil to WebAssembly and runs it with wazero. Nothing else needs to
be installed.

The program's standard input, output and error are those of wil. Its
first (read) reads **all of standard input**, so at a terminal it waits for end
of file (Ctrl-D) before it gives the first item. A program that never reads does
not wait.

(write VALUE) and (write-bytevector BYTES) go to standard output;
(write-error VALUE) goes to standard error.

Every program and module has the forms **cond** (without =>), **and**, **or**
and **let***, and the procedures map, for-each, filter, reverse, member, assoc,
equal?, <= and >=. map and for-each take one list or more; equal? compares pairs
and strings by their contents and everything else as eq? does. A program cannot
redefine or set! any of these names.

# ERRORS

A source the compiler refuses is reported as FILE:LINE:COL: MESSAGE, and the
exit code is 65. When the form at fault is written more than once in the same
definition, the first is given and the others follow, as in (also at 7:9).

An error, such as (car 5), ends the program with a line on standard error,
wil error CODE: VALUE, unless a guard catches it.

(guard (NAME HANDLER ...) BODY ...)
: the value of the last BODY. If an error ends the body, NAME is bound to the
  error, the handlers are evaluated and the last one gives the value. What the
  body had already done, such as a set! or output, stays done.

(error MESSAGE), (error MESSAGE VALUE)
: raise an error of the program's own, code 26. MESSAGE is a string. Not
  caught, it ends the program with wil error 26: MESSAGE: VALUE.

(error-code E), (error-value E), (error-message E)
: the number of the caught error, the value it carries, and the words for it,
  such as "not a pair: 5". Without a value, error-value gives the unspecified
  value.

Some codes a program may meet: 1 not a pair, 2 not a number, 3 number out of
range, 4 division by zero, 5 unbound symbol, 6 not a procedure, 7 wrong number
of arguments, 11 wrong type of object, 12 index or range error, 21 input or
output failed, 24 a function of the host failed, 26 raised by error.

guard does not catch (Os.exit CODE), running out of memory or of stack, or an
internal error of wil. Like cond, it is not known to eval. wil,
and a program that embeds it, can catch errors; a compiled module run by
another WebAssembly engine cannot, and its guard is error 19.

A program cannot define guard, error, error-code, error-value or error-message.

A program in modules is compiled, built and run with the verbs, and its source
is tested, vetted and laid out with the others. Each verb has a page of its
own: wil help VERB, or wil VERB -h.

compile
: compile a module to Name.wasm and Name.symb

build
: write an application directory for a module that has a main

run
: run an application directory or a compiled module

repl
: type wil and see what it gives, one input at a time

test
: run the tests in Name_test.wil files

vet
: report mistakes in .wil files that are very likely wrong

fmt
: lay out .wil files in the one wil way

help
: show this page, the list of topics (help index) or one topic's page

version
: display the version and the release hash, as -v does

license
: display the license, as -l does

# OPTIONS

-h, -help [TOPIC]
: display this page, or one topic's page; -help index lists the topics

-v, -version
: display the version and the release hash

-l, -license
: display the license

# EXIT STATUS

For wil FILE.wil and **run**:

0
: the program ran, or a module's main called (Os.exit 0) under **run**

any code from 0 to 255
: a module's main called (Os.exit CODE) under **run**; a bare program
  (FILE.wil with no module form) cannot import Os, so it cannot choose its code

1
: the program trapped: an error that no guard caught (see wil(1))

2
: the command line is wrong

65
: the compiler refused the source, or a module could not be loaded: an import is
  missing, its files are out of step, or the module has no main

66
: FILE.wil, or a compiled file for **run**, is missing or unreadable

70
: the compiled program could not be loaded

Each verb's page gives its own codes; wil-exit-status(7) has them all.

# SEE ALSO

wil-compile(1), wil-build(1), wil-run(1), wil-repl(1),
wil-test(1), wil-vet(1), wil-fmt(1),
wil-imports(7), wil-modules(7), wil-exit-status(7)
