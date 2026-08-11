#!/bin/sh

set -e

SRIOV_DP_SYS_BINARY_DIR="/usr/bin/"
LOG_DIR=""
LOG_LEVEL=10
RESOURCE_PREFIX=""
CONFIG_FILE=""
USE_CDI=false

usage()
{
    /bin/echo -e "This is an entrypoint script for SR-IOV Network Device Plugin"
    /bin/echo -e ""
    /bin/echo -e "./entrypoint.sh"
    /bin/echo -e "\t-h --help"
    /bin/echo -e "\t--log-dir=$LOG_DIR"
    /bin/echo -e "\t--log-level=$LOG_LEVEL"
    /bin/echo -e "\t--resource-prefix=$RESOURCE_PREFIX"
    /bin/echo -e "\t--config-file=$CONFIG_FILE"
    /bin/echo -e "\t--use-cdi"
}

while [ "$1" != "" ]; do
    case "$1" in
        *=*)
            PARAM="${1%%=*}"
            VALUE="${1#*=}"
            ;;
        -h|--help|--use-cdi)
            PARAM="$1"
            VALUE=""
            ;;
        *)
            echo "ERROR: invalid parameter format \"$1\""
            usage
            exit 1
            ;;
    esac
    case "$PARAM" in
        -h | --help)
            usage
            exit
            ;;
        --log-dir)
            LOG_DIR=$VALUE
            ;;
        --log-level)
            LOG_LEVEL=$VALUE
            ;;
        --resource-prefix)
            RESOURCE_PREFIX=$VALUE
            ;;
        --config-file)
            CONFIG_FILE=$VALUE
            ;;
        --use-cdi)
            USE_CDI=true
            ;;
        *)
            echo "ERROR: unknown parameter \"$PARAM\""
            usage
            exit 1
            ;;
    esac
    shift
done

set -- -v "$LOG_LEVEL"

if [ "$LOG_DIR" != "" ]; then
    case "$LOG_DIR" in
        *..* | /*)
            echo "ERROR: invalid log directory"
            exit 1
            ;;
    esac

    mkdir -p "/var/log/$LOG_DIR"
    set -- "$@" --log_dir "/var/log/$LOG_DIR" --alsologtostderr
else
    set -- "$@" --logtostderr
fi

if [ "$RESOURCE_PREFIX" != "" ]; then
    set -- "$@" --resource-prefix "$RESOURCE_PREFIX"
fi

if [ "$CONFIG_FILE" != "" ]; then
    set -- "$@" --config-file "$CONFIG_FILE"
fi

if [ "$USE_CDI" = true ]; then
    set -- "$@" --use-cdi
fi

exec "$SRIOV_DP_SYS_BINARY_DIR/sriovdp" "$@"
