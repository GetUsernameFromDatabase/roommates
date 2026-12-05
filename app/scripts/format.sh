#!/bin/bash
SCRIPT_DIR=$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )

templ fmt $SCRIPT_DIR/..
cd $SCRIPT_DIR/.. && golangci-lint fmt
