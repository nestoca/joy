package internal

import (
	"bytes"
	"encoding/json/v2"
	"io"

	"github.com/spf13/cobra"
)

type IO struct {
	Out io.Writer
	Err io.Writer
	In  io.Reader
}

func IoFromCommand(cmd *cobra.Command) IO {
	return IO{
		Out: cmd.OutOrStdout(),
		Err: cmd.ErrOrStderr(),
		In:  cmd.InOrStdin(),
	}
}

// ToJSONReader return an io.Reader of the argument serialized to JSON.
// It is a utility for converting values to streams of json without having to do the json.Marshal dance and error handling.
// If there's an error marhsalling the value it will emitted when trying to read from the reader.
func ToJSONReader(value any) io.Reader {
	data, err := json.Marshal(value)
	if err != nil {
		pr, pw := io.Pipe()
		pw.CloseWithError(err)
		return pr
	}
	return bytes.NewReader(data)
}
