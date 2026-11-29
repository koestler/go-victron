package veble

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/koestler/go-victron/veconst"
	"github.com/koestler/go-victron/velog"
)

type DecryptedFrame struct {
	RecordType     veconst.BleRecordType
	DecryptedBytes []byte
}

var ErrInvalidEncryptionKey = errors.New("invalid encryption key")
var ErrEncryptionKeyMismatch = errors.New("encryption key does not match the key used by the sender")

// DecryptFrame decrypts the given EncryptedFrame using the provided encryption key and returns a DecryptedFrame.
// l is a logger that logs debug information including key bytes, IV, and decrypted bytes. Pass NoOppLogger{} to disable logging.
func DecryptFrame(ef EncryptedFrame, encryptionKey []byte, l velog.Logger) (df DecryptedFrame, error error) {
	l.Printf("decrypt frame len=%d, encryptedBytes=%x", len(ef.EncryptedBytes), ef.EncryptedBytes)

	if len(encryptionKey) != 16 {
		return df, fmt.Errorf("%w: expected 16 bytes, got %d", ErrInvalidEncryptionKey, len(encryptionKey))
	}

	// the first key byte is only a hint, it does not prove that the whole key is correct
	if encryptionKey[0] != ef.KeyByte {
		return df, fmt.Errorf("%w: frame=0x%02X", ErrEncryptionKeyMismatch, ef.KeyByte)
	}

	// decrypt rawBytes using aes-ctr algorithm
	// encryption key of config is fixed to 32 hex chars, so 16 bytes, so 128-bit AES is used here
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return df, fmt.Errorf("%w: %s", ErrInvalidEncryptionKey, err)
	}

	// CTR is a stream cipher: no padding is needed and the output has exactly the length of the ciphertext
	df.DecryptedBytes = make([]byte, len(ef.EncryptedBytes))

	// iv needs to be 16 bytes for 128-bit AES, use nonce and pad with 0
	ivBytes := make([]byte, 16)
	binary.LittleEndian.PutUint16(ivBytes, ef.IV)

	l.Printf("iv=%d, ivBytes=%x, len=%d", ef.IV, ivBytes, len(ivBytes))

	ctrStream := cipher.NewCTR(block, ivBytes)
	ctrStream.XORKeyStream(df.DecryptedBytes, ef.EncryptedBytes)

	l.Printf("decryptedBytes=%x, len=%d", df.DecryptedBytes, len(df.DecryptedBytes))

	df.RecordType = ef.RecordType
	return df, nil
}
