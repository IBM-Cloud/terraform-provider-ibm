#!/usr/bin/env bash
# Runs the tests of the App Configuration service through the Makefile.
#
#   ibm/service/appconfiguration/guide/appconfiguration-test.sh unit [regex]           unit tests (fake API), all or the ones whose name matches the regex
#   ibm/service/appconfiguration/guide/appconfiguration-test.sh acc all                acceptance tests of every resource
#   ibm/service/appconfiguration/guide/appconfiguration-test.sh acc <resource>...      acceptance tests of one or more resources
#   ibm/service/appconfiguration/guide/appconfiguration-test.sh list                   resources that have acceptance tests
#   ibm/service/appconfiguration/guide/appconfiguration-test.sh                        asks what to run
#
# Acceptance tests run against an existing instance. Fill in the settings below, or set the
# environment variables, or keep them in a `.env` file in the repository root. A value that is
# already in the environment wins over `.env`, and `.env` wins over the settings below.
# Do not commit a real API key: keep it in `.env`, which git ignores.

# ---- Settings (acceptance tests) ----------------------------------------------------------------
API_KEY=""        # IC_API_KEY: API key of the account that owns the instance. Required.
INSTANCE_GUID=""  # IBM_APPCONFIG_GUID: GUID of the existing App Configuration instance. Required.
REGION=""         # IC_REGION: region of the instance, e.g. us-south. Optional.
SERVICE_URL=""    # IBMCLOUD_APP_CONFIG_API_ENDPOINT: override of the App Configuration URL. Optional.
IAM_URL=""        # IBMCLOUD_IAM_API_ENDPOINT: override of the IAM URL. Optional.
# -------------------------------------------------------------------------------------------------

set -uo pipefail

ROOT="$(cd "$(dirname "$0")/../../../.." && pwd)"  # the repository root
PKG_DIR="ibm/service/appconfiguration"
cd "$ROOT" || exit 1
export PATH="/usr/local/go/bin:$PATH"

# All the tests are in one package. The acceptance tests of a resource are found by name:
# resource, and the pattern of the names of its tests (TestAccIbmAppConfig<pattern>).
ACC_TESTS=(
	"collection:Collection"
	"environment:Environment"
	"feature:Feature"
	"feature_rule:Rule"
	"guarded_rollout:GuardedRollout"
	"metric:Metric"
	"origin_config:OriginConfig"
	"property:Propert"
	"segment:Segment"
)

acc_resources() {
	local entry
	for entry in "${ACC_TESTS[@]}"; do echo "${entry%%:*}"; done
}

usage() {
	sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'
	echo "Acceptance resources: $(acc_resources | tr '\n' ' ')"
	exit "${1:-0}"
}

# The provider prints a long [INFO]/[WARN] banner when it loads. It is hidden, the exit code is kept.
run_make() {
	make "$@" 2>&1 | grep -v '^\[INFO\]\|^\[WARN\]'
	return "${PIPESTATUS[0]}"
}

unit() {
	# Acceptance tests skip themselves without TF_ACC, so a plain run is only unit tests.
	local args=()
	[[ -n "${1:-}" ]] && args=("-run=$1")
	run_make test TEST="./$PKG_DIR/" TESTARGS="${args[*]:-}"
}

# Sets the variables the provider reads. Order of precedence: environment, .env, settings of this script.
load_settings() {
	local names=(IC_API_KEY IBM_APPCONFIG_GUID IC_REGION IBMCLOUD_APP_CONFIG_API_ENDPOINT IBMCLOUD_IAM_API_ENDPOINT)
	local defaults=("$API_KEY" "$INSTANCE_GUID" "$REGION" "$SERVICE_URL" "$IAM_URL")
	local shell_values=() i
	for name in "${names[@]}"; do shell_values+=("${!name:-}"); done
	if [[ -f .env ]]; then
		set -a
		# shellcheck disable=SC1091
		. ./.env >/dev/null 2>&1
		set +a
	fi
	for i in "${!names[@]}"; do
		local value="${shell_values[$i]:-${!names[$i]:-${defaults[$i]}}}"
		[[ -n "$value" ]] && export "${names[$i]}=$value"
	done
	return 0
}

acc() {
	[[ $# -eq 0 ]] && usage 1
	load_settings
	for var in IC_API_KEY IBM_APPCONFIG_GUID; do
		[[ -z "${!var:-}" ]] && { echo "$var must be set: fill in the settings of the script, or use .env."; exit 1; }
	done
	echo "Instance: $IBM_APPCONFIG_GUID${IC_REGION:+ ($IC_REGION)}${IBMCLOUD_APP_CONFIG_API_ENDPOINT:+ at $IBMCLOUD_APP_CONFIG_API_ENDPOINT}"

	local pattern="" known name entry
	known="$(acc_resources)"
	if [[ "$1" == "all" ]]; then
		pattern="TestAcc"
	else
		for name in "$@"; do
			grep -qx "$name" <<<"$known" || { echo "No acceptance tests for: $name (see: list)"; exit 1; }
			for entry in "${ACC_TESTS[@]}"; do
				[[ "${entry%%:*}" == "$name" ]] && pattern+="${pattern:+|}TestAccIbmAppConfig${entry#*:}"
			done
		done
		pattern="^($pattern)"
	fi
	# -p=1: the tests share one instance and use fixed ids, so they must not run at the same time.
	run_make testacc TEST="./$PKG_DIR/" TESTARGS="-run=$pattern -p=1" TEST_TIMEOUT=120m
}

menu() {
	PS3="Run: "
	select choice in "Unit tests (all)" "Unit tests (by name)" "Acceptance tests (all)" "Acceptance tests (one resource)" "Quit"; do
		case "$REPLY" in
		1) unit ;;
		2) read -r -p "Test name regex: " name && unit "$name" ;;
		3) acc all ;;
		4) read -r -p "Resource(s), separated by spaces: " names && acc $names ;;
		*) exit 0 ;;
		esac
		break
	done
}

case "${1:-}" in
unit) unit "${2:-}" ;;
acc) shift && acc "$@" ;;
list) acc_resources ;;
"") menu ;;
-h | --help | help) usage ;;
*) usage 1 ;;
esac
