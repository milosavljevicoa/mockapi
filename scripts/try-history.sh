#!/usr/bin/env bash
#
# Walks through the Endpoints and History panes with real traffic.
#
#   Terminal 1:  make run               (press enter to start the server)
#   Terminal 2:  scripts/try-history.sh [port]     (default 9000)
#
# Start from a freshly opened app, so that the counts below match.

set -euo pipefail

port="${1:-9000}"
channel="try-history"
base="http://localhost:${port}/${channel}"

# send METHOD PATH [curl options...]
send() {
  local method="$1" path="$2"
  shift 2
  curl --silent --show-error --output /dev/null --request "$method" "$@" "${base}${path}"
}

send_json() {
  send "$1" "$2" --header 'Content-Type: application/json' --data-binary "$3"
}

# send_many COUNT PATH
send_many() {
  local i
  for ((i = 1; i <= $1; i++)); do
    send_json POST "$2" "{\"number\":$i}"
  done
}

# items_json COUNT prints a JSON body with that many items.
items_json() {
  awk -v count="$1" 'BEGIN {
    printf "{\"items\":["
    for (i = 1; i <= count; i++) {
      printf "%s{\"id\":%d,\"name\":\"item %d\"}", (i > 1 ? "," : ""), i, i
    }
    printf "]}"
  }'
}

step() { printf '\n\033[1m== %s\033[0m\n' "$1"; }
look() { printf '   - %s\n' "$@"; }
pause() {
  printf '\n   [enter] %s ' "$1"
  read -r _
}

if ! curl --silent --output /dev/null --max-time 2 "http://localhost:${port}/"; then
  echo "Nothing answers on port ${port}. Run 'make run' in another terminal and press enter to start the server." >&2
  exit 1
fi

step "1. One row per Endpoint"
pause "send 6 Requests to 3 Endpoints"
send_json POST "/users/1" '{"event":"created"}'
send_json POST "/users/1" '{"event":"updated"}'
send_json POST "/users/1?source=ci" '{"event":"pushed"}'
send GET "/users/1"
send GET "/ping"
send GET "/ping"
look "Select the Channel '${channel}', then press 2 for the Endpoints pane." \
  "3 rows: GET /ping 2, GET /users/1 1, POST /users/1 3." \
  "The Request with ?source=ci is in the same row as the other POSTs."

step "2. The whole History in one scroll"
pause "send JSON, form and empty bodies to POST /orders"
send_json POST "/orders" "$(items_json 15)"
send POST "/orders" --data 'name=Ana&city=Novi+Sad'
send POST "/orders"
send_json POST "/orders" "$(items_json 12)"
look "Select POST /orders and press 3. The title says '1 of 4'." \
  "j / k and ctrl-d / ctrl-u scroll through all 4. The bar and the title follow the top one." \
  "gg goes to the newest, G to the end of the oldest." \
  "Scroll into the items, then press l and h: you land on the start of the older or newer Request." \
  "Scroll down again and press space: you are back at the start of the selected Request." \
  "a shows one tab at a time, [ and ] change the tab, r switches raw and pretty."

step "3. New Requests do not move the screen"
look "Scroll to the middle of any Request in POST /orders."
pause "send 3 more to it, and 2 to GET /ping"
for _ in 1 2 3; do send_json POST "/orders" '{"late":true}'; done
send GET "/ping"
send GET "/ping"
look "The text you were reading has not moved. The position in the title went up by 3, to 'of 7'." \
  "The rows show +3 for POST /orders and +2 for GET /ping." \
  "gg clears the +3. Selecting GET /ping clears the +2."

step "4. Response Rule for an Endpoint"
look "Select POST /orders, press e, set the status to 500, and save with ctrl-s."
pause "send 1 Request to POST /orders"
send_json POST "/orders" '{"after":"rule"}'
look "Press gg in the History: the newest shows 500, the older ones still show 200." \
  "'Next matching call' appears only under the newest. D deletes the rule."

step "5. A large body"
pause "send a JSON body of several MB to POST /large"
items_json 100000 | send POST "/large" --header 'Content-Type: application/json' --data-binary @-
look "Select POST /large. A short pause when it opens is expected. Scrolling should be smooth."

step "6. Removal at the Cap of 100"
pause "send 5 Requests to POST /survivor"
send_many 5 "/survivor"
look "Select POST /survivor, press 3, then G. The title says '5 of 5'."
pause "send 97 to POST /busy, which removes the 2 oldest of /survivor"
send_many 97 "/busy"
look "The title says '3 of 3': the oldest one left is selected." \
  "All other Endpoints are gone, because the Cap is shared."
pause "send 3 more, which removes the rest of /survivor"
send_many 3 "/busy"
look "Only POST /busy 100 is left, and it is selected."

step "Done"
look "Also try: / to filter Endpoints, w for the Watch View and enter to open a Request from it," \
  "and a terminal narrower than 100 columns. Quitting the app discards everything."
