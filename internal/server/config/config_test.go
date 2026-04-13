package config_test

import (
	"os"
	"testing"

	"github.com/vukit/dacose/internal/server/config"
)

func TestRead(t *testing.T) {
	t.Parallel()

	var (
		err      error
		filename string
	)

	filename = "../../../configs/nonexistent.json"

	_, err = config.New(&filename)
	if err == nil {
		t.Error(err)
	}

	filename = "../../../configs/incorrect.json"
	incorrectJson := `{"common": {}, "sensors": [{"name": "cpu", "enable": true, "metrics": ["usage"]}] "collectors": []}`
	os.WriteFile(filename, []byte(incorrectJson), 0600)

	_, err = config.New(&filename)
	if err == nil {
		t.Error(err)
	}

	os.Remove(filename)

	filename = "../../../configs/global.json"

	_, err = config.New(&filename)
	if err != nil {
		t.Error(err)
	}
}
