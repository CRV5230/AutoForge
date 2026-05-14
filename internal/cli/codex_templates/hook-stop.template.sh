#!/bin/sh
set -eu

echo "Reminder: tests green is not release approval."
echo "A human decision plus autoforge release status is still required."
autoforge --dir "$PWD" gate || true
autoforge --dir "$PWD" release status || true
