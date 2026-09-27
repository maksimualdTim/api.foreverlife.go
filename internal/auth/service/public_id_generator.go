package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

const (
	publicIDLength = 8
	publicIDBits   = 40

	publicIDMax = uint64(1)<<publicIDBits - 1

	publicIDAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
)

var ErrPublicIDOutOfRange = errors.New(
	"user id exceeds public id range",
)

type publicIDGenerator struct {
	secret []byte
}

func NewPublicIDGenerator(
	secret string,
) *publicIDGenerator {
	return &publicIDGenerator{
		secret: []byte(secret),
	}
}

func (g *publicIDGenerator) Generate(
	id int64,
) (string, error) {
	if id <= 0 || uint64(id) > publicIDMax {
		return "", ErrPublicIDOutOfRange
	}

	value := g.permute(uint64(id))

	return encodeBase32(value), nil
}

func (g *publicIDGenerator) permute(
	value uint64,
) uint64 {
	const (
		halfBits = 20
		mask     = uint64(1<<halfBits) - 1
		rounds   = 6
	)

	left := (value >> halfBits) & mask
	right := value & mask

	for round := byte(0); round < rounds; round++ {
		f := g.roundFunction(
			right,
			round,
		) & mask

		left, right = right, left^f
	}

	return ((left & mask) << halfBits) |
		(right & mask)
}

func (g *publicIDGenerator) roundFunction(
	value uint64,
	round byte,
) uint64 {
	mac := hmac.New(
		sha256.New,
		g.secret,
	)

	var data [9]byte

	data[0] = round

	binary.BigEndian.PutUint64(
		data[1:],
		value,
	)

	_, _ = mac.Write(data[:])

	sum := mac.Sum(nil)

	return binary.BigEndian.Uint64(sum[:8])
}

func encodeBase32(
	value uint64,
) string {
	result := make(
		[]byte,
		publicIDLength,
	)

	for i := publicIDLength - 1; i >= 0; i-- {
		result[i] = publicIDAlphabet[value&31]

		value >>= 5
	}

	return string(result)
}
