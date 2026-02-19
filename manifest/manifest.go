package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type Manifest struct {
	Basename string
	Sha256   [32]byte
}

type prettyManifest struct {
	Basename string
	Sha256   string
}

func (m Manifest) Format() string {
	var pretty = prettyManifest{
		Basename: m.Basename,
		Sha256: fmt.Sprintf("%x", m.Sha256),
	}
	jsonBytes, err := json.Marshal(pretty)
	if err != nil {
		panic(err)
	}

	var buffer bytes.Buffer
	json.Indent(&buffer, jsonBytes, "", "  ")
	return buffer.String()
}

func Create(basename string, sha256 []byte) Manifest {
	if len(sha256) != 32 {
		panic(
			fmt.Sprintf(
				"Wrong size of slice passed as sha256; should be exactly 32 bytes, got %d",
				len(sha256),
			),
		)
	}

	return Manifest{
		Basename: basename,
		Sha256:   ([32]byte)(sha256),
	}
}
