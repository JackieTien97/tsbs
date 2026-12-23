package iotdb

import (
	"fmt"
	"strings"
	"time"

	"github.com/benchant/tsbs/cmd/tsbs_generate_queries/uses/devops"
	"github.com/benchant/tsbs/cmd/tsbs_generate_queries/uses/iot"
	"github.com/benchant/tsbs/cmd/tsbs_generate_queries/utils"
	"github.com/benchant/tsbs/pkg/query"
)

const (
	iotdbTimeFmt      = "2006-01-02 15:04:05"
	iotdbTableTimeFmt = "2006-01-02T15:04:05.000000000-07:00"
)

// BaseGenerator contains settings specific for IoTDB
type BaseGenerator struct {
	BasicPath      string // e.g. "root.sg" is basic path of "root.sg.device". default : "root"
	BasicPathLevel int32  // e.g. 0 for "root", 1 for "root.device"
	SqlDialect     string // "tree" (default) or "table"
}

// IsTableModel returns true when generating queries for IoTDB's relational table model.
func (g *BaseGenerator) IsTableModel() bool {
	return strings.EqualFold(g.SqlDialect, "table")
}

// formatTableTime formats a timestamp in UTC using IoTDB table model's ISO-8601 datetime literal format.
func formatTableTime(t time.Time) string {
	return t.UTC().Format(iotdbTableTimeFmt)
}

// GenerateEmptyQuery returns an empty query.IoTDB.
func (g *BaseGenerator) GenerateEmptyQuery() query.Query {
	return query.NewIoTDB()
}

// fillInQuery fills the query struct with data.
func (g *BaseGenerator) fillInQuery(qi query.Query, humanLabel, humanDesc, sql string) {
	q := qi.(*query.IoTDB)
	q.HumanLabel = []byte(humanLabel)
	q.HumanDescription = []byte(humanDesc)
	q.SqlQuery = []byte(sql)
}

// fillInAggregation fills the aggregation query struct with data.
func (g *BaseGenerator) fillInAggregation(qi query.Query, humanLabel, humanDesc string,
	aggregationPaths []string, startTime, endTime int64) {
	q := qi.(*query.IoTDB)
	q.HumanLabel = []byte(humanLabel)
	q.HumanDescription = []byte(humanDesc)

	q.AggregatePaths = aggregationPaths
	q.StartTime = startTime
	q.EndTime = endTime
}

// NewDevops creates a new devops use case query generator.
func (g *BaseGenerator) NewDevops(start, end time.Time, scale int) (utils.QueryGenerator, error) {
	core, err := devops.NewCore(start, end, scale)

	if err != nil {
		return nil, err
	}

	d := &Devops{
		BaseGenerator: g,
		Core:          core,
	}

	return d, nil
}

// NewIoT creates a new iot use case query generator (supported in IoTDB table model).
func (g *BaseGenerator) NewIoT(start, end time.Time, scale int) (utils.QueryGenerator, error) {
	if !g.IsTableModel() {
		return nil, fmt.Errorf("use case 'iot' is only supported for IoTDB table model (specify --sql-dialect table)")
	}
	core, err := iot.NewCore(start, end, scale)
	if err != nil {
		return nil, err
	}
	return &IoT{
		BaseGenerator: g,
		Core:          core,
	}, nil
}
