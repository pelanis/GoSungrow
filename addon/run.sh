#!/usr/bin/with-contenv bashio

set -uo pipefail

readonly OPTIONS=/data/options.json
readonly FIRST_DELAY=60
readonly MAX_DELAY=3600
readonly HEALTHY_AFTER=900

option() {
    jq --raw-output --arg key "$1" '.[$key] // "" | tostring' "${OPTIONS}"
}

mqtt_option() {
    local value
    value="$(option "mqtt_$1")"
    if [[ -z "${value}" && "${HAS_MQTT_SERVICE}" == true ]]; then
        value="$(bashio::services mqtt "$2")"
    fi
    echo "${value:-${3:-}}"
}

next_delay() {
    local previous="$1" ran="$2"
    if (( previous == 0 || ran >= HEALTHY_AFTER )); then
        echo "${FIRST_DELAY}"
    elif (( previous * 2 > MAX_DELAY )); then
        echo "${MAX_DELAY}"
    else
        echo "$(( previous * 2 ))"
    fi
}

stop() {
    kill "${child}" 2>/dev/null
    exit 0
}

HAS_MQTT_SERVICE=false
if [[ -z "$(option mqtt_host)" ]] && bashio::services.available mqtt; then
    HAS_MQTT_SERVICE=true
fi

export HOME=/data
GOSUNGROW_HOST="$(option sungrow_host)"
GOSUNGROW_USER="$(option sungrow_user)"
GOSUNGROW_PASSWORD="$(option sungrow_password)"
GOSUNGROW_MQTT_HOST="$(mqtt_option host host core-mosquitto)"
GOSUNGROW_MQTT_PORT="$(mqtt_option port port 1883)"
GOSUNGROW_MQTT_USER="$(mqtt_option user username)"
GOSUNGROW_MQTT_PASSWORD="$(mqtt_option password password)"
export GOSUNGROW_HOST GOSUNGROW_USER GOSUNGROW_PASSWORD
export GOSUNGROW_MQTT_HOST GOSUNGROW_MQTT_PORT GOSUNGROW_MQTT_USER GOSUNGROW_MQTT_PASSWORD

appkey="$(option sungrow_appkey)"
if [[ -n "${appkey}" ]]; then
    export GOSUNGROW_APPKEY="${appkey}"
fi

child=""
trap stop TERM INT

delay=0
while true; do
    bashio::log.info "Syncing ${GOSUNGROW_HOST} to MQTT at ${GOSUNGROW_MQTT_HOST}:${GOSUNGROW_MQTT_PORT}"
    started="${SECONDS}"
    /usr/local/bin/GoSungrow mqtt run &
    child=$!
    wait "${child}"
    ran=$(( SECONDS - started ))
    delay="$(next_delay "${delay}" "${ran}")"
    bashio::log.warning "GoSungrow stopped after ${ran}s, retrying in ${delay}s"
    sleep "${delay}" &
    child=$!
    wait "${child}"
done
