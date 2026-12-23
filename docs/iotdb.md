# TSBS Supplemental Guide: Apache IoTDB

**This should be read *after* the main README.**

Apache IoTDB (Database for Internet of Things) is an IoT native database with
high performance for data management and analysis, deployable on the edge and
the cloud. For more details about Apache IoTDB, please take a look at:
[https://iotdb.apache.org/](https://iotdb.apache.org/)

This supplemental guide explains how the data generated for TSBS is stored,
additional flags available when using the data importer (`tsbs_load_iotdb`),
and additional flags available for the query runner (`tsbs_run_queries_iotdb`).

## Data format

Use the same `--sql-dialect` value for `tsbs_generate_data`, `tsbs_load_iotdb`,
`tsbs_generate_queries`, and `tsbs_run_queries_iotdb`. The default is `tree`.
All four commands also accept `--sql_dialect`.

| Dialect | Timestamp unit in the data file and on the server | Example for 2023-03-01 00:00:00 UTC |
|---|---|---|
| `tree` (default) | Milliseconds (`ms`) | `1677628800000` |
| `table` | Nanoseconds (`ns`) | `1677628800000000000` |

Both formats use two types of pseudo-CSV rows. The loader passes the integer
timestamp to IoTDB in the unit shown above.

- `0,measurement,deviceID,tag,tag key and tag values` supplies device metadata.
- `1,measurement,deviceID,timestamp,insert values` supplies a reading.

### Tree model example

`deviceID` describes the storage path which is composed of several nodes.
IoTDB uses storage groups to manage data. For example, in test case `devops`,
if `measurementName` is `cpu` while `hostname` tag is `host_0`, then `deviceID`
is `root.cpu.host_0`.
`hostname` in `devops` test cases is one of primary keys, and each `hostname`
specifies a unique device, so it's selected to be part of `deviceID`. But other
tags are not so important and their values do not change during whole testing,
so they are designed to be stored in a node named `_tags` as attributes.
For more details about how IoTDB manage attributes of a node, please take a look
at [Timeseries Management](https://iotdb.apache.org/UserGuide/Master/Operate-Metadata/Timeseries.html#create-timeseries).

The following example uses `cpu-only`.

```text
0,cpu,host_0,tag,'hostname'='host_0','region'='eu-west-1','datacenter'='eu-west-1c','rack'='87','os'='Ubuntu16.04LTS','arch'='x64','team'='NYC','service'='18','service_version'='1','service_environment'='production'
1,cpu,host_0,1677628800000,58,2,24,61,22,63,6,44,80,38
```

---

## `tsbs_load_iotdb` Additional Flags

### IoTDB related

#### `-host` (type: `string`, default: `localhost`)

Hostname of IoTDB instance.

#### `-port` (type: `string`, default: `6667`)

Which port to connect to on the database host.

#### `-user` (type: `string`, default: `root`)

The username of user who connect to IoTDB.

#### `-password` (type: `string`, default: `root`)

The password for user connecting to IoTDB.

#### `-timeout` (type: `int`, default: `0`)

Session timeout check in millisecond. After session config initialization,
client will try to get response from database server to make sure the connection
is established. This argument is the session timeout in millisecond. Use 0 for
no timeout.

#### `-records-max-rows` (type: `int`, default: `0`)

Session use `insertRecords` to insert data into database. This argument is the
max size (max rows) of records. Use 0 for no limit. If this argument is 0,
`tsbs_load_iotdb` will insert all data in a batch at one time, that means the
behavior is equal to setting this arguments as `batch-size`.

**Warning!** If this value is set too small, the insertion performance will be
seriously reduced.

#### `-aligned-timeseries` (type: `bool`, default: `true`)

Using aligned timeseries for all metrics if set true. That means using
InsertAlignedRecords, which is faster than InsertRecords.

#### `-store-tags` (type: `bool`, default: `true`)

Store tags if set true.

#### `-tablet-size` (type: `int`, default: `20`)

When tablet-size is set more than `0`, using `insertTablets` interface to load data to IoTDB; 
when tablet-size is set less or equals than `0`, using `insertRecords` interface to load data to IoTDB.

---

## `tsbs_run_queries_iotdb` Additional Flags

### IoTDB related

#### `-host` (type: `string`, default: `localhost`)

Hostname of IoTDB instance.

#### `-port` (type: `string`, default: `6667`)

Which port to connect to on the database host.

#### `-user` (type: `string`, default: `root`)

The username of user who connect to IoTDB.

#### `-password` (type: `string`, default: `root`)

The password for user connecting to IoTDB.

#### `-use-groupby` (type: `bool`, default: `false`)

Used to accelerate the query performance of `single-groupby-1-1-1` (tree model only).

#### `-sql-dialect` (type: `string`, default: `tree`)

Selects the IoTDB SQL dialect: `tree` (default, fully backwards compatible with existing tree model benchmarks) or `table` (IoTDB relational table model using `iotdb-client-go/v2`). Both `--sql-dialect` and `--sql_dialect` are accepted.

#### `-timeout` (type: `int64`, default: `0`)

Query timeout in milliseconds. Use `0` for no timeout.

---

## Table Model Support (`--sql-dialect table`)

### Timestamp precision

Set `timestamp_precision=ns` in `conf/iotdb-system.properties` **before the first
startup** of the IoTDB instance used for table benchmarks. IoTDB fixes this
setting at initialization. Use separate instances for tree benchmarks in
milliseconds and table benchmarks in nanoseconds. The table loader checks the
server precision before recreating the database. The query runner checks it
before executing benchmark queries.

**Regenerate both data and query files** with `--sql-dialect=table` when upgrading
from earlier millisecond-based table runs. Use a fresh directory for the files.
Data rows carry no unit marker. Supplying millisecond values to a nanosecond
instance can place modern readings near January 1970.

Table SQL uses UTC literals with nine fractional digits for precise `[start, end)`
filters. For example, `2016-01-01T00:00:00.123456789+00:00` represents
`1451606400123456789` in the data file. TimescaleDB uses microsecond precision,
so a sample within a microsecond of a boundary can produce different results
even with the same seed. Sampling intervals, time buckets and timeouts keep
their documented units.

### Table Schema Design

Each TSBS measurement is mapped to a table inside the database specified by `--db-name` (default: `benchmark`):

- **`devops` / `cpu-only` / `cpu-single`**:
  - Tables: `cpu`, `diskio`, `disk`, `kernel`, `mem`, `net`, `nginx`, `postgresl`, `redis`
  - Primary `TAG` column: `hostname STRING TAG`
  - Static `ATTRIBUTE` columns: `region`, `datacenter`, `rack`, `os`, `arch`, `team`, `service`, `service_version`, `service_environment` (plus table-specific attributes such as `path`/`fstype` on `disk`, `serial` on `diskio`, `interface` on `net`, `port`/`server` on `nginx` and `redis`)
  - `FIELD` columns: all measurement metrics (`INT64` / `DOUBLE`)
- **`iot`**:
  - Tables: `readings`, `diagnostics`
  - Primary `TAG` column: `name STRING TAG`
  - Static `ATTRIBUTE` columns (all `STRING ATTRIBUTE`): `fleet`, `driver`, `model`, `device_version`, `load_capacity`, `fuel_capacity`, `nominal_fuel_consumption` (numeric attributes are cast to `DOUBLE` only when used in arithmetic or numeric aggregations)
  - `FIELD` columns:
    - `readings`: `latitude`, `longitude`, `elevation`, `velocity`, `heading`, `grade`, `fuel_consumption` (`DOUBLE`)
    - `diagnostics`: `fuel_state` (`DOUBLE`), `current_load` (`DOUBLE`), `status` (`INT64`)

### Supported Query Scenarios (Aligned with TimescaleDB)

- **`devops` / `cpu-only` (16 query types)**: `single-groupby-1-1-1`, `single-groupby-1-1-12`, `single-groupby-1-8-1`, `single-groupby-5-1-1`, `single-groupby-5-1-12`, `single-groupby-5-8-1`, `cpu-max-all-1`, `cpu-max-all-8`, `cpu-max-all-32-24`, `double-groupby-1`, `double-groupby-5`, `double-groupby-all`, `groupby-orderby-limit`, `high-cpu-1`, `high-cpu-all`, `lastpoint`.
- **`iot` (13 query types)**: `last-loc`, `single-last-loc`, `low-fuel`, `high-load`, `stationary-trucks`, `long-driving-sessions`, `long-daily-sessions`, `avg-vs-projected-fuel-consumption`, `avg-daily-driving-duration`, `avg-daily-driving-session`, `avg-load`, `daily-activity`, `breakdown-frequency`.

### Notes for Cross-Database Comparison & Tuning

- **`breakdown-frequency` semantics**: IoTDB table model uses `CAST(count_if(status = 0) AS DOUBLE) / count(*) >= 0.5` to accurately measure 10-minute windows where at least 50% of readings have `status = 0`. Upstream TimescaleDB's TSBS SQL (`count(STATUS = 0) / count(*) >= 0.5`) has a known PostgreSQL quirk where `count(boolean)` counts all non-NULL rows (both `true` and `false`) and applies integer division; IoTDB's result matches the semantically corrected PostgreSQL SQL (`(count(*) FILTER (WHERE status = 0))::double precision / count(*) >= 0.5`).
- **`avg-daily-driving-session`** returns `duration` in **milliseconds** (`DOUBLE`). The expression `avg(CAST(stop_time AS INT64) - CAST(start_time AS INT64)) / 1000000.0` converts the mean from nanoseconds to milliseconds. A 20-minute session yields `1200000`.
- **Table-mode `-tablet-size` default**: When `--sql-dialect=table` is used and `-tablet-size` is not explicitly set, `tsbs_load_iotdb` defaults the tablet flush size to `-batch-size` (default `10000`).

### Example End-to-End Commands (Table Model)

The examples use a dedicated benchmark database. By default the loader
recreates it on each run.

```bash
# 1. Generate table data with nanosecond timestamps
./bin/tsbs_generate_data --use-case=devops --seed=123 --scale=100 \
  --timestamp-start="2016-01-01T00:00:00Z" --timestamp-end="2016-01-04T00:00:00Z" \
  --log-interval="10s" --format=iotdb --sql-dialect=table --file=/tmp/iotdb_table_devops_data

# 2. Load data into IoTDB table model
./bin/tsbs_load_iotdb --host=127.0.0.1 --port=6667 --db-name=benchmark \
  --sql-dialect=table --workers=4 --batch-size=10000 --file=/tmp/iotdb_table_devops_data

# 3. Generate queries for table model
./bin/tsbs_generate_queries --use-case=devops --seed=123 --scale=100 \
  --timestamp-start="2016-01-01T00:00:00Z" --timestamp-end="2016-01-04T00:00:00Z" \
  --queries=100 --query-type=single-groupby-1-1-1 --format=iotdb \
  --sql-dialect=table --file=/tmp/iotdb_table_query

# 4. Run queries against IoTDB table model
./bin/tsbs_run_queries_iotdb --host=127.0.0.1 --port=6667 --db-name=benchmark \
  --sql-dialect=table --workers=4 --file=/tmp/iotdb_table_query

# Or run the full-cycle helper script:
./scripts/full_cycle_minitest/full_cycle_minitest_iotdb.sh -sql_dialect table -use_case devops
./scripts/full_cycle_minitest/full_cycle_minitest_iotdb.sh -sql_dialect table -use_case iot
```

For the individual shell scripts, set `SQL_DIALECT=table` for data generation,
loading, query generation and execution. With `FORMATS=iotdb`,
`scripts/generate_data.sh` creates `iotdb_table-data.gz` for table runs and
`iotdb-data.gz` for tree runs. `scripts/load/load_iotdb.sh` selects the
corresponding file unless `DATA_FILE` or `DATA_FILE_NAME` overrides it.
