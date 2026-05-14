#!/bin/sh
set -eu

autoforge --dir "$PWD" status || true
