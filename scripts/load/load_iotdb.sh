#!/bin/bash

# Parse optional CLI arguments (e.g., -sql_dialect table / --sql-dialect table)
while [[ $# -gt 0 ]]; do
    case "$1" in
        -sql_dialect|--sql_dialect|--sql-dialect)
            SQL_DIALECT="$2"
            shift 2
            ;;
        -sql_dialect=*|--sql_dialect=*|--sql-dialect=*)
            SQL_DIALECT="${1#*=}"
            shift
            ;;
        *)
            EXTRA_ARGS="${EXTRA_ARGS} $1"
            shift
            ;;
    esac
done

# Ensure loader is available
EXE_FILE_NAME=${EXE_FILE_NAME:-$(which tsbs_load_iotdb)}
if [[ -z "$EXE_FILE_NAME" ]]; then
    echo "tsbs_load_iotdb not available. It is not specified explicitly and not found in \$PATH"
    exit 1
fi

# Load parameters - common
SQL_DIALECT=${SQL_DIALECT:-tree}
if [[ "${SQL_DIALECT}" == [Tt][Aa][Bb][Ll][Ee] ]]; then
    DATA_FILE_NAME=${DATA_FILE_NAME:-iotdb_table-data.gz}
else
    DATA_FILE_NAME=${DATA_FILE_NAME:-iotdb-data.gz}
fi
DATABASE_USER=${DATABASE_USER:-root}
DATABASE_PWD=${DATABASE_PWD:-root}
DATABASE_NAME=${DATABASE_NAME:-benchmark}
DATABASE_HOST=${DATABASE_HOST:-localhost}
DATABASE_PORT=${DATABASE_PORT:-6667}

# Load parameters - IoTDB specific
ALIGNED_TIMESERIES=${ALIGNED_TIMESERIES:-true}
STORE_TAGS=${STORE_TAGS:-true}
HASH_WORKERS=${HASH_WORKERS:-false}
FLOW_CONTROL=${FLOW_CONTROL:-true}
TABLET_SIZE=${TABLET_SIZE:-""}
TIMEOUT=${TIMEOUT:-0}

EXE_DIR=${EXE_DIR:-$(dirname $0)}
source ${EXE_DIR}/load_common.sh

TABLET_FLAG=""
if [[ -n "${TABLET_SIZE}" ]]; then
    TABLET_FLAG="--tablet-size=${TABLET_SIZE}"
fi

if [[ "${DATA_FILE}" == *.gz ]]; then
    CAT_CMD="gunzip -c"
else
    CAT_CMD="cat"
fi

${CAT_CMD} ${DATA_FILE} | $EXE_FILE_NAME \
    --host=${DATABASE_HOST} \
    --port=${DATABASE_PORT} \
    --user=${DATABASE_USER} \
    --password=${DATABASE_PWD} \
    --db-name=${DATABASE_NAME} \
    --sql-dialect=${SQL_DIALECT} \
    --workers=${NUM_WORKERS} \
    --batch-size=${BATCH_SIZE} \
    --reporting-period=${REPORTING_PERIOD} \
    --do-create-db=${DO_CREATE_DB} \
    --aligned-timeseries=${ALIGNED_TIMESERIES} \
    --store-tags=${STORE_TAGS} \
    --hash-workers=${HASH_WORKERS} \
    --flow-control=${FLOW_CONTROL} \
    --timeout=${TIMEOUT} \
    ${TABLET_FLAG} \
    ${EXTRA_ARGS}
