package checksum

import (
	"crypto/sha256"
	"io"
)

// 32KiB
// This gets faster the bigger the buffer, but let's not eat all the system's
// RAM...this is still much faster than sha256sum
const BUFSIZ = 0x8000

func Hash(reader io.Reader) []byte {
	var hash = sha256.New()
	var buffer = make([]byte, BUFSIZ)
	for {
		n, err := reader.Read(buffer)
		if err == nil {
			// TODO: is this math right?
			m, err := hash.Write(buffer[0:n])
			if err != nil {
				panic(err)
			}
			if m != n {
				panic("Whoops, we wrote the wrong number of bytes to the HASH function...")
			}
		} else if err == io.EOF {
			break
		} else {
			panic(err)
		}
	}

	return hash.Sum(nil)
}
