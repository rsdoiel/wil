package cli

// helpText is the wil(1) page. Each verb and concept has a page of its own in
// topics.go; this one is the overview, and its EXIT STATUS shares exitGeneral
// with wil-exit-status(7).
const helpText = `---
title: {app_name}
section: 1
header: user manual
footer: version {version} {release_hash}
date: {release_date}
author: R. S. Doiel
---

# NAME

{app_name} - compile and run a WAT Implemented Lisp program

# SYNOPSIS

{app_name} FILE.wil

{app_name} compile Name.wil

{app_name} build [-o DIR] Name.wil

{app_name} run Name [ARG ...]

{app_name} repl

{app_name} test [-v] [-run PATTERN] [-timeout DURATION] [PATH ...]

{app_name} vet [PATH ...]

{app_name} fmt [-list] [-d] [PATH ...]

{app_name} help [index | TOPIC]

{app_name} version

{app_name} license

{app_name} -h | -v | -l

# DESCRIPTION

Compiles FILE.wil to WebAssembly and runs it with wazero. Nothing else needs to
be installed.

The program's standard input, output and error are those of {app_name}. Its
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
internal error of {app_name}. Like cond, it is not known to eval. {app_name},
and a program that embeds it, can catch errors; a compiled module run by
another WebAssembly engine cannot, and its guard is error 19.

A program cannot define guard, error, error-code, error-value or error-message.

A program in modules is compiled, built and run with the verbs, and its source
is tested, vetted and laid out with the others. Each verb has a page of its
own: {app_name} help VERB, or {app_name} VERB -h.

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

For {app_name} FILE.wil and **run**:

` + exitGeneral + `
Each verb's page gives its own codes; {app_name}-exit-status(7) has them all.

# SEE ALSO

{app_name}-compile(1), {app_name}-build(1), {app_name}-run(1), {app_name}-repl(1),
{app_name}-test(1), {app_name}-vet(1), {app_name}-fmt(1),
{app_name}-imports(7), {app_name}-modules(7), {app_name}-exit-status(7)
`
