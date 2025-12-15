package eth

import (
	"crypto/ecdsa"
	"strings"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/pkg/errors"
)

type GeneratedWallet struct {
	Address    string
	PrivateKey string
}

func GenerateWalletWithSeed() (*GeneratedWallet, error) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate private key")
	}

	privateKeyBytes := crypto.FromECDSA(privateKey)

	privateKeyHex := hexutil.Encode(privateKeyBytes)
	privateKeyHex = strings.TrimLeft(privateKeyHex, "0x")

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	address := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()

	return &GeneratedWallet{
		Address:    address,
		PrivateKey: privateKeyHex,
	}, nil
}
