package tagaktion

import (
	"testing"

	"github.com/mdopp/homes/internal/protokoll/protokollfake"
)

func TestMain(m *testing.M) { protokollfake.Main(m) }
