---
name: project
description: Guidelines for working with the project's tools
---

# Project

Tools for this project are written in dagger code. Dagger pipelines are writting in Go code
and are found in `.dagger` directories.

## Checks

To run build checks and tests, call `dagger check`, do this at the end before
creating a pull request.

## Generate

If generated files are out of date, call `dagger generate`. This is required
after changes to SQL files, protobufs or tailwind css. It is also required
if exported functions in dagger code are changed.