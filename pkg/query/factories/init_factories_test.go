package factories

import (
	"testing"

	"github.com/benchant/tsbs/cmd/tsbs_generate_queries/databases/iotdb"
	"github.com/benchant/tsbs/pkg/query/config"
	"github.com/benchant/tsbs/pkg/targets/constants"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/require"
)

func TestInitQueryFactoriesIoTDBSameWithTimescaleDB(t *testing.T) {
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	cfg := &config.QueryGeneratorConfig{}
	cfg.AddToFlagSet(fs)

	flagVal, err := fs.GetBool("same-with-timescaledb")
	require.NoError(t, err)
	require.False(t, flagVal, "same-with-timescaledb should default to false")

	dialectVal, err := fs.GetString("sql-dialect")
	require.NoError(t, err)
	require.Equal(t, "table", dialectVal, "sql-dialect should default to table")

	for _, want := range []bool{false, true} {
		cfg := &config.QueryGeneratorConfig{
			SameWithTimescaleDB: want,
		}
		cfg.SqlDialect = "table"
		facs := InitQueryFactories(cfg)
		gen, ok := facs[constants.FormatIoTDB].(*iotdb.BaseGenerator)
		require.True(t, ok)
		require.Equal(t, want, gen.SameWithTimescaleDB)
	}
}
