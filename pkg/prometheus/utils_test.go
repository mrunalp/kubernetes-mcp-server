package prometheus

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type UtilsSuite struct {
	suite.Suite
}

func (s *UtilsSuite) TestParseTimestamp() {
	s.Run("parses RFC3339 timestamp", func() {
		ts, err := ParseTimestamp("2024-01-15T10:30:00Z")
		s.NoError(err)
		s.Equal(2024, ts.Year())
		s.Equal(time.January, ts.Month())
		s.Equal(15, ts.Day())
		s.Equal(10, ts.Hour())
		s.Equal(30, ts.Minute())
	})

	s.Run("parses Unix timestamp", func() {
		ts, err := ParseTimestamp("1705315800")
		s.NoError(err)
		s.Equal(int64(1705315800), ts.Unix())
	})

	s.Run("parses Unix timestamp with milliseconds", func() {
		ts, err := ParseTimestamp("1705315800.123")
		s.NoError(err)
		s.Equal(int64(1705315800), ts.Unix())
	})

	s.Run("returns error for empty timestamp", func() {
		_, err := ParseTimestamp("")
		s.Error(err)
		s.Contains(err.Error(), "empty")
	})

	s.Run("returns error for invalid format", func() {
		_, err := ParseTimestamp("not-a-timestamp")
		s.Error(err)
		s.Contains(err.Error(), "must be RFC3339")
	})
}

func (s *UtilsSuite) TestParseDuration() {
	s.Run("parses Go-style duration", func() {
		d, err := ParseDuration("1h30m")
		s.NoError(err)
		s.Equal(90*time.Minute, d)
	})

	s.Run("parses seconds", func() {
		d, err := ParseDuration("30s")
		s.NoError(err)
		s.Equal(30*time.Second, d)
	})

	s.Run("parses minutes", func() {
		d, err := ParseDuration("5m")
		s.NoError(err)
		s.Equal(5*time.Minute, d)
	})

	s.Run("parses hours", func() {
		d, err := ParseDuration("2h")
		s.NoError(err)
		s.Equal(2*time.Hour, d)
	})

	s.Run("parses days", func() {
		d, err := ParseDuration("1d")
		s.NoError(err)
		s.Equal(24*time.Hour, d)
	})

	s.Run("parses weeks", func() {
		d, err := ParseDuration("1w")
		s.NoError(err)
		s.Equal(7*24*time.Hour, d)
	})

	s.Run("parses years", func() {
		d, err := ParseDuration("1y")
		s.NoError(err)
		s.Equal(365*24*time.Hour, d)
	})

	s.Run("returns error for empty duration", func() {
		_, err := ParseDuration("")
		s.Error(err)
		s.Contains(err.Error(), "empty")
	})

	s.Run("returns error for invalid format", func() {
		_, err := ParseDuration("abc")
		s.Error(err)
	})

	s.Run("returns error for invalid unit", func() {
		_, err := ParseDuration("5x")
		s.Error(err)
		s.Contains(err.Error(), "invalid duration unit")
	})
}

func TestUtils(t *testing.T) {
	suite.Run(t, new(UtilsSuite))
}
