#!/usr/bin/env bash
#
# Run each surface profile's sample lint config against a fixture project.
#
# A profile's boundary-enforcement ADR carries a sample lint config, and a
# project receives it at scaffold. This script proves the sample with the real
# linter: it takes the config out of the ADR, writes it into a small fixture
# project, and checks two things. The clean fixture passes, so the config loads
# and reports none of the imports the ADR allows. Then, for each rule, one file
# with an import the rule forbids fails lint with a report that names the rule.
#
# Usage: profile-lint.sh [--strict] [profile ...]
#
#   profile     go, dart-flutter, or typescript-react; default is all three
#   --strict    exit 1 when a profile's tools are missing, for CI; without it
#               the profile is skipped and the script says so
#
# The config is read from the ADR every run, never from a copy beside the
# fixture: a copy would pass while the ADR drifted. The fixtures are under
# testdata/profile-lint/ beside this script, one directory per profile, and the
# script works on a copy of each in a temporary directory. The directory is
# named testdata so that `go build ./...` at the repository root skips it: an
# npm package installed in a fixture by hand can hold Go files.
#
# Tools, per profile
#   go                 go, golangci-lint
#   dart-flutter       flutter, which brings dart
#   typescript-react   node, npm
#
# Environment
#   PROFILE_LINT_GOLANGCI   the golangci-lint binaries to run the Go fixture
#                           under, separated by spaces (default golangci-lint).
#                           ADR-GO-02 makes a claim about v2.12 and v2.16, so CI
#                           names one of each.
#
# Exit codes
#   0   every profile that ran passed
#   1   a check failed, or --strict was given and a tool was missing
#   64  the arguments are wrong

set -uo pipefail

here=$(cd "$(dirname "$0")" && pwd)
readonly here
readonly surfaces="$here/../skills/codefall-scaffold/templates/surfaces"
readonly fixtures="$here/testdata/profile-lint"

strict=0
profiles=()
for argument in "$@"; do
  case $argument in
    --strict) strict=1 ;;
    go | dart-flutter | typescript-react) profiles+=("$argument") ;;
    *)
      printf 'usage: profile-lint.sh [--strict] [go|dart-flutter|typescript-react ...]\n' >&2
      exit 64
      ;;
  esac
done
[ ${#profiles[@]} -gt 0 ] || profiles=(go dart-flutter typescript-react)

work=$(mktemp -d)
readonly work
trap 'rm -rf "$work"' EXIT

failures=0
checks=0

pass() {
  checks=$((checks + 1))
  printf '  ok    %s\n' "$1"
}

# fail <what> [output]: count a failure and show what the tool printed.
fail() {
  checks=$((checks + 1))
  failures=$((failures + 1))
  printf '  FAIL  %s\n' "$1"
  if [ -n "${2:-}" ]; then
    printf '%s\n' "$2" | sed 's/^/        /'
  fi
}

# missing <profile> <tool>: a tool the profile needs is not on PATH.
missing() {
  if [ "$strict" -eq 1 ]; then
    fail "$1: $2 is not on PATH"
  else
    printf '  skip  %s: %s is not on PATH\n' "$1" "$2"
  fi
}

# adr_block <adr> <pattern>: print the first fenced block of the ADR that holds
# a line matching the pattern.
adr_block() {
  awk -v pattern="$2" '
    /^```/ {
      if (!inside) { inside = 1; block = ""; found = 0; next }
      if (found) { printf "%s", block; done = 1; exit }
      inside = 0
      next
    }
    inside { block = block $0 "\n"; if ($0 ~ pattern) found = 1 }
    END { if (!done) exit 1 }
  ' "$1"
}

# copy_fixture <profile>: copy the fixture into the work directory, without the
# dependencies a run by hand leaves beside it, and change into the copy.
copy_fixture() {
  mkdir -p "$work/$1"
  (cd "$fixtures/$1" && tar -cf - --exclude=node_modules --exclude=.dart_tool .) |
    (cd "$work/$1" && tar -xf -)
  cd "$work/$1" || return
}

# The command that lints the fixture in the current directory, and a command
# that must succeed first on a fixture holding a violation. Each profile sets
# both. `compiles` is how a Go violation is shown to be the linter's to catch:
# an import the compiler rejects never reaches the linter.
lint=()
compiles=()

# expect_clean <label>: the fixture as it stands passes lint. When it does not,
# the config did not load or reports an allowed import, and the caller skips the
# violations: each would fail on the same output and say nothing more.
expect_clean() {
  local output
  if output=$("${lint[@]}" 2>&1); then
    pass "$1: the clean fixture passes"
  else
    fail "$1: the clean fixture fails lint, so its violations were not run" "$output"
    return 1
  fi
}

# expect_report <label> <file> <contents> <expected>: with the file added, lint
# fails and its output holds the expected text. The file is removed afterwards.
expect_report() {
  local label=$1 file=$2 contents=$3 expected=$4
  local output status created=""

  if [ ! -d "$(dirname "$file")" ]; then
    created=$(dirname "$file")
    mkdir -p "$created"
  fi
  printf '%s\n' "$contents" >"$file"

  if [ ${#compiles[@]} -gt 0 ] && ! output=$("${compiles[@]}" 2>&1); then
    fail "$label: the violation does not compile, so the linter never sees it" "$output"
  else
    output=$("${lint[@]}" 2>&1)
    status=$?
    if [ "$status" -eq 0 ]; then
      fail "$label: lint passed"
    elif ! grep -qF -- "$expected" <<<"$output"; then
      fail "$label: lint failed without reporting \"$expected\"" "$output"
    else
      pass "$label"
    fi
  fi

  rm -f "$file"
  [ -z "$created" ] || rmdir "$created"
}

# --- go ----------------------------------------------------------------------
#
# The config is the `.golangci.yml` in ADR-GO-02, with the fixture's module path
# and its one component filled in. Every violation is a blank import, which
# compiles; an unused named import would fail `go build` and hide the linter.
# Layer direction inside a component cannot be proven by importing the package
# beside the one that holds the violation, because that is an import cycle. The
# fixture's `infrastructure/clock` exists so `application/` has an
# infrastructure package it can import.

go_violation() {
  local label=$1 directory=$2 package=$3 import=$4 list=$5
  expect_report "$label" "$directory/zz_violation.go" \
    "package $package

import _ \"$import\"" \
    "import '$import' is not allowed from list '$list'"
}

run_go() {
  local module=example.com/fixture
  local orders=internal/orders/internal
  local binary version

  command -v go >/dev/null || { missing go go; return; }
  for binary in ${PROFILE_LINT_GOLANGCI:-golangci-lint}; do
    command -v "$binary" >/dev/null || { missing go "$binary"; return; }
  done

  copy_fixture go || return
  if ! adr_block "$surfaces/go/adrs/ADR-GO-02-boundary-enforcement.md" '^version: "2"' |
    sed -e "s#<module>#$module#g" -e 's#<component>#orders#g' >.golangci.yml; then
    fail "go: ADR-GO-02 holds no .golangci.yml block"
    return
  fi

  compiles=(go build ./...)
  for binary in ${PROFILE_LINT_GOLANGCI:-golangci-lint}; do
    version=$("$binary" version --short 2>/dev/null || printf 'unknown')
    lint=("$binary" run ./...)
    local at="go, golangci-lint $version"

    expect_clean "$at" || continue
    go_violation "$at: domain/ imports net/http" \
      "$orders/domain" domain net/http domain-layer
    go_violation "$at: domain/ imports database/sql" \
      "$orders/domain" domain database/sql domain-layer
    go_violation "$at: domain/ imports a shared presentation module" \
      "$orders/domain" domain "$module/internal/shared/presentation/httpx" domain-layer
    go_violation "$at: application/ imports net/http" \
      "$orders/application" application net/http application-layer
    go_violation "$at: application/ imports database/sql" \
      "$orders/application" application database/sql application-layer
    go_violation "$at: application/ imports infrastructure/" \
      "$orders/application" application "$module/$orders/infrastructure/clock" application-layer
    go_violation "$at: infrastructure/ imports presentation/" \
      "$orders/infrastructure" infrastructure "$module/$orders/presentation" infrastructure-layer
    go_violation "$at: presentation/ imports infrastructure/" \
      "$orders/presentation" presentation "$module/$orders/infrastructure" presentation-layer
    go_violation "$at: a shared module imports a component" \
      internal/shared/infrastructure/proof proof "$module/internal/orders" shared-modules
    go_violation "$at: a shared domain module imports net/http" \
      internal/shared/domain/identity identity net/http domain-layer
    go_violation "$at: a shared domain module imports a shared presentation module" \
      internal/shared/domain/identity identity "$module/internal/shared/presentation/httpx" domain-layer
  done
}

# --- dart-flutter ------------------------------------------------------------
#
# The config is the `import_lint` block in ADR-DART-03, with the fixture's
# package name filled in, written as `analysis_options.yaml`. The sample names
# its one component `orders`, and so does the fixture. The fixture depends on
# Flutter, so the `package:flutter` rule meets a real Flutter import. The sample
# shows that rule alone of the seven the ADR asks for, one per forbidden
# package, so it is the one proven here.

dart_violation() {
  local label=$1 file=$2 import=$3 rule=$4
  expect_report "$label" "$file" "import '$import';" "$import • $rule"
}

run_dart_flutter() {
  local app=package:fixture
  local orders=lib/components/orders/src
  local output

  command -v flutter >/dev/null || { missing dart-flutter flutter; return; }
  command -v dart >/dev/null || { missing dart-flutter dart; return; }

  copy_fixture dart-flutter || return
  if ! adr_block "$surfaces/dart-flutter/adrs/ADR-DART-03-boundary-enforcement.md" '^import_lint:' |
    sed -e 's#<app>#fixture#g' >analysis_options.yaml; then
    fail "dart-flutter: ADR-DART-03 holds no import_lint block"
    return
  fi
  if ! output=$(flutter pub get 2>&1); then
    fail "dart-flutter: flutter pub get failed" "$output"
    return
  fi

  compiles=()
  lint=(dart run import_lint)

  expect_clean dart-flutter || return
  dart_violation "dart-flutter: domain/ imports application/" \
    "$orders/domain/zz_violation.dart" ../application/place_order.dart \
    domain_imports_nothing_outward
  dart_violation "dart-flutter: domain/ imports a shared infrastructure module" \
    "$orders/domain/zz_violation.dart" "$app/shared/infrastructure/http/http.dart" \
    domain_imports_nothing_outward
  dart_violation "dart-flutter: application/ imports infrastructure/" \
    "$orders/application/zz_violation.dart" ../infrastructure/api_order_repository.dart \
    application_imports_only_domain
  dart_violation "dart-flutter: application/ imports a shared infrastructure module" \
    "$orders/application/zz_violation.dart" "$app/shared/infrastructure/http/http.dart" \
    application_imports_only_domain
  dart_violation "dart-flutter: infrastructure/ imports presentation/" \
    "$orders/infrastructure/zz_violation.dart" ../presentation/order_page.dart \
    infrastructure_not_presentation
  dart_violation "dart-flutter: presentation/ imports infrastructure/" \
    "$orders/presentation/zz_violation.dart" ../infrastructure/api_order_repository.dart \
    presentation_not_infrastructure
  dart_violation "dart-flutter: a shared module imports a component" \
    lib/shared/infrastructure/http/src/zz_violation.dart "$app/components/orders/orders.dart" \
    shared_not_components
  dart_violation "dart-flutter: app/ imports past a facade" \
    lib/app/zz_violation.dart "$app/components/orders/src/domain/order.dart" \
    app_uses_facades
  dart_violation "dart-flutter: domain/ imports Flutter" \
    "$orders/domain/zz_violation.dart" package:flutter/widgets.dart \
    inner_rings_not_flutter
  dart_violation "dart-flutter: application/ imports Flutter" \
    "$orders/application/zz_violation.dart" package:flutter/widgets.dart \
    inner_rings_not_flutter
  dart_violation "dart-flutter: a shared domain module imports Flutter" \
    lib/shared/domain/identity/src/zz_violation.dart package:flutter/foundation.dart \
    inner_rings_not_flutter
  dart_violation "dart-flutter: a shared domain module imports a shared infrastructure module" \
    lib/shared/domain/identity/src/zz_violation.dart "$app/shared/infrastructure/http/http.dart" \
    domain_imports_nothing_outward
  dart_violation "dart-flutter: a component imports past another component's facade" \
    "$orders/infrastructure/zz_violation.dart" "$app/components/billing/src/domain/invoice.dart" \
    orders_uses_facades
}

# --- typescript-react --------------------------------------------------------
#
# The config is the `eslint.config.mjs` in ADR-TS-03, as written: its patterns
# capture the component's name, so there is nothing to fill in. Two of the
# violations are there for a setting, not a rule. The alias import from
# `presentation/` passes when the `import/resolver` setting is missing, and
# `react` from `domain/` passes when `checkAllOrigins` is.

ts_violation() {
  local label=$1 file=$2 import=$3 expected=$4
  expect_report "$label" "$file" "import \"$import\";" "$expected"
}

run_typescript_react() {
  local orders=src/orders
  local output

  command -v node >/dev/null || { missing typescript-react node; return; }
  command -v npm >/dev/null || { missing typescript-react npm; return; }

  copy_fixture typescript-react || return
  if ! adr_block "$surfaces/typescript-react/adrs/ADR-TS-03-boundary-enforcement.md" \
    'boundaries/dependencies' >eslint.config.mjs; then
    fail "typescript-react: ADR-TS-03 holds no eslint config block"
    return
  fi
  if ! output=$(npm ci --no-audit --no-fund 2>&1); then
    fail "typescript-react: npm ci failed" "$output"
    return
  fi

  compiles=()
  lint=(./node_modules/.bin/eslint .)
  local package='to entities of module with origin "external" and module source'
  local element='to elements of type'

  expect_clean typescript-react || return
  ts_violation "typescript-react: domain/ imports React" \
    "$orders/domain/zz-violation.ts" react "$package \"react\""
  ts_violation "typescript-react: application/ imports React" \
    "$orders/application/zz-violation.ts" react "$package \"react\""
  ts_violation "typescript-react: a shared domain module imports React" \
    src/shared/domain/identity/zz-violation.ts react "$package \"react\""
  ts_violation "typescript-react: domain/ imports a package that is not on innerPackages" \
    "$orders/domain/zz-violation.ts" lodash "$package \"lodash\""
  ts_violation "typescript-react: domain/ imports a Node module" \
    "$orders/domain/zz-violation.ts" node:fs 'module source "node:fs"'
  ts_violation "typescript-react: domain/ imports application/" \
    "$orders/domain/zz-violation.ts" ../application/place-order "$element \"application\""
  ts_violation "typescript-react: application/ imports infrastructure/" \
    "$orders/application/zz-violation.ts" ../infrastructure/api-order-repository \
    "$element \"infrastructure\""
  ts_violation "typescript-react: infrastructure/ imports presentation/" \
    "$orders/infrastructure/zz-violation.ts" ../presentation/order-page \
    "$element \"presentation\""
  ts_violation "typescript-react: presentation/ imports infrastructure/" \
    "$orders/presentation/zz-violation.ts" ../infrastructure/api-order-repository \
    "$element \"infrastructure\""
  ts_violation "typescript-react: presentation/ imports infrastructure/ by a path alias" \
    "$orders/presentation/zz-violation.ts" @/orders/infrastructure/api-order-repository \
    "$element \"infrastructure\""
  ts_violation "typescript-react: domain/ imports a shared infrastructure module" \
    "$orders/domain/zz-violation.ts" ../../shared/infrastructure/http "$element \"shared\""
  ts_violation "typescript-react: application/ imports a shared infrastructure module" \
    "$orders/application/zz-violation.ts" ../../shared/infrastructure/http "$element \"shared\""
  ts_violation "typescript-react: a shared domain module imports a shared infrastructure module" \
    src/shared/domain/identity/zz-violation.ts ../../infrastructure/http "$element \"shared\""
  ts_violation "typescript-react: domain/ imports past a shared domain module's index.ts" \
    "$orders/domain/zz-violation.ts" ../../shared/domain/identity/user-id \
    "$element \"shared-domain\""
  ts_violation "typescript-react: presentation/ imports past a shared module's index.ts" \
    "$orders/presentation/zz-violation.ts" ../../shared/infrastructure/http/api-client \
    "$element \"shared\""
  ts_violation "typescript-react: a shared module imports a component" \
    src/shared/infrastructure/http/zz-violation.ts ../../../orders "$element \"component\""
  ts_violation "typescript-react: a component imports past another component's index.ts" \
    "$orders/infrastructure/zz-violation.ts" ../../billing/domain/invoice "$element \"domain\""
  ts_violation "typescript-react: the composition root imports past an index.ts" \
    src/zz-violation.ts ./orders/domain/order "$element \"domain\""
  ts_violation "typescript-react: domain/ imports its own component's index.ts" \
    "$orders/domain/zz-violation.ts" .. 'Denied by policy'
}

# --- run ---------------------------------------------------------------------

for profile in "${profiles[@]}"; do
  printf '%s\n' "$profile"
  case $profile in
    go) run_go ;;
    dart-flutter) run_dart_flutter ;;
    typescript-react) run_typescript_react ;;
  esac
  cd "$here" || exit 1
done

printf '\n%d checks, %d failed\n' "$checks" "$failures"
[ "$failures" -eq 0 ]
