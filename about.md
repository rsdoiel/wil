---
title: wil
abstract: |-
  WAT Implemented Lisp (wil) is an experiment in a Lisp that is bootstrapped from a small hand-written WebAssembly seed with a compiler, written in wil, that compiles itself. A Go program using wazero hosts the WebAssembly and tests it; the language itself does not depend on Go. The seed is written in small, test-gated pieces that small local language models can learn from.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/wil
version: 0.0.2
license_url: https://opensource.org/licenses/BSD-3-Clause

programming_language:
  - Go >= 1.27.5
  - WebAssembly text format (WAT)

keywords:
  - lisp
  - webassembly
  - wazero
  - bootstrapping
  - self-hosting

date_released: 2026-12-29
---

About this software
===================

## wil 0.0.2

The language is renamed from rl to wil, WAT Implemented Lisp: the command is wil, source files end in .wil, the Go module is github.com/rsdoiel/wil, and a run-time error reads wil error CODE: VALUE. A program can now catch errors with guard, raise its own with error, and read them with error-code, error-value and error-message; those five names can no longer be defined. A compile error says where it is, as file:line:col: message. New verbs: wil version and wil license.

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)






WAT Implemented Lisp (wil) is an experiment in a Lisp that is bootstrapped from a small hand-written WebAssembly seed with a compiler, written in wil, that compiles itself. A Go program using wazero hosts the WebAssembly and tests it; the language itself does not depend on Go. The seed is written in small, test-gated pieces that small local language models can learn from.

- [License](https://opensource.org/licenses/BSD-3-Clause)
- [Code Repository](https://github.com/rsdoiel/wil)
  - [Issue Tracker](https://github.com/rsdoiel/wil/issues)

## Programming languages

- Go >= 1.27.5
- WebAssembly text format (WAT)




## Software Requirements

- Go >= 1.27.5
- wabt >= 1.0.36 (wat2wasm, development time only)
- wasmtime >= 48.0.11 (development time only)
- Pandoc >= 3 (development time only)


## Software Suggestions

- CMTools >= 0.0.45b
- GNU Make >= 3


