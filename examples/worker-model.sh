#!/usr/bin/env bash
# worker-model.sh — choose an OpenCode worker model based on DeepSeek Go rates.
#
# Peak (Mon–Fri): 01:00–04:00 and 06:00–10:00 UTC
#   -> PEAK_MODEL      (default: opencode/deepseek-v4.1-flash-free)
# Off-peak and weekends:
#   -> OFF_PEAK_MODEL  (default: opencode-go/deepseek-v4.1-flash)
#
# Usage:
#   worker-model.sh            # print the model id
#   worker-model.sh --explain  # human-readable reason on stderr
#   worker-model.sh --json     # machine-readable JSON
#
# Override:
#   PEAK_MODEL=... OFF_PEAK_MODEL=... worker-model.sh
set -u

PEAK_MODEL="${PEAK_MODEL:-opencode/deepseek-v4.1-flash-free}"
OFF_PEAK_MODEL="${OFF_PEAK_MODEL:-opencode-go/deepseek-v4.1-flash}"

dow=$(date -u +%u)   # 1=Mon .. 7=Sun
hh=$(date -u +%H)
mm=$(date -u +%M)
t=$((10#$hh * 60 + 10#$mm))

peak=0
if [ "$dow" -le 5 ]; then
  if { [ "$t" -ge 60 ] && [ "$t" -lt 240 ]; } || { [ "$t" -ge 360 ] && [ "$t" -lt 600 ]; }; then
    peak=1
  fi
fi

if [ "$peak" -eq 1 ]; then
  window="PEAK"
  model="$PEAK_MODEL"
else
  window="OFF-PEAK"
  model="$OFF_PEAK_MODEL"
fi

case "${1:-}" in
  --explain)
    printf 'UTC %s (day %s, %s:%s) -> %s\n' \
      "$(date -u +%Y-%m-%dT%H:%MZ)" "$dow" "$hh" "$mm" "$window" >&2
    ;;
  --json)
    printf '{"model":"%s","window":"%s","utc":"%s","day":%s,"hour":"%s","minute":"%s"}\n' \
      "$model" "$window" "$(date -u +%Y-%m-%dT%H:%MZ)" "$dow" "$hh" "$mm"
    exit 0
    ;;
  --help|-h)
    sed -n '2,18p' "$0" | sed 's/^# \{0,1\}//'
    exit 0
    ;;
esac

printf '%s\n' "$model"
