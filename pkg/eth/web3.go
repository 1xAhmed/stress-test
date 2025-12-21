package eth

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethernitychain/stress-test/pkg/config"
	"github.com/ethernitychain/stress-test/pkg/sql"
	"github.com/metachris/eth-go-bindings/erc20"
	"github.com/pkg/errors"
	"github.com/starclusterteam/go-starbox/log"
	"golang.org/x/crypto/sha3"
	"golang.org/x/sync/semaphore"
)

type Web3Client struct {
	url     string
	chainID int
	client  *ethclient.Client
}

func NewWeb3Client(url string, chainID int) (EthereumClient, error) {
	if url == "" {
		return nil, errors.Errorf("web3 url cannot be empty")
	}

	cl, err := ethclient.Dial(url)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create web3 eth client")
	}

	client := &Web3Client{
		url:     url,
		chainID: chainID,
		client:  cl,
	}
	return client, nil
}

func (c *Web3Client) GetLatestBlock(ctx context.Context) (*big.Int, error) {
	blockNumber, err := c.client.BlockNumber(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get block number")
	}
	return big.NewInt(int64(blockNumber)), nil
}

func (c *Web3Client) GetNativeBalances(ctx context.Context, addresses []string) (map[string]*big.Int, error) {
	response := make(map[string]*big.Int)

	wg := sync.WaitGroup{}
	mtx := sync.Mutex{}
	lock := semaphore.NewWeighted(5)

	for _, address := range addresses {
		wg.Add(1)

		go func(address string) {
			defer wg.Done()
			if err := lock.Acquire(ctx, 1); err != nil {
				log.Errorf("failed to aquire lock: %v", err)
				return
			}
			defer lock.Release(1)

			balance, err := c.GetNativeBalance(ctx, address)
			if err != nil {
				log.Errorf("failed to get balance for address %s: %v", address, err)
				return
			}

			mtx.Lock()
			response[address] = balance
			mtx.Unlock()
		}(address)
	}

	wg.Wait()

	return response, nil
}

func (c *Web3Client) GetNativeBalance(ctx context.Context, address string) (*big.Int, error) {
	addr := common.HexToAddress(address)

	balance, err := c.client.BalanceAt(ctx, addr, nil)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get balance for address %s", address)
	}
	return balance, nil
}

func (c *Web3Client) GetERC20Balances(ctx context.Context, token string, addresses []string) (map[string]*big.Int, error) {
	response := make(map[string]*big.Int)

	wg := sync.WaitGroup{}
	mtx := sync.Mutex{}
	lock := semaphore.NewWeighted(5)

	for _, address := range addresses {
		wg.Add(1)

		go func(address string) {
			defer wg.Done()
			if err := lock.Acquire(ctx, 1); err != nil {
				log.Errorf("failed to aquire lock: %v", err)
				return
			}
			defer lock.Release(1)

			balance, err := c.GetERC20Balance(ctx, token, address)
			if err != nil {
				log.Errorf("failed to get erc20 balance for address %s: %v", address, err)
				return
			}

			mtx.Lock()
			response[address] = balance
			mtx.Unlock()
		}(address)
	}

	wg.Wait()

	return response, nil
}

func (c *Web3Client) GetERC20Balance(ctx context.Context, token string, address string) (*big.Int, error) {
	tokenABI, err := erc20.NewErc20(common.HexToAddress(token), c.client)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to create erc20 contract for address %s", token)
	}

	addr := common.HexToAddress(address)

	balance, err := tokenABI.BalanceOf(nil, addr)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get erc20 balance for address %s", address)
	}

	return balance, nil
}

func GetAddressFromPrivateKey(privateKey string) (string, error) {
	privateKeyBytes := common.FromHex(normalizePrivateKey(privateKey))
	privateKeyECDSA, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return "", errors.Wrap(err, "failed to convert private key to ECDSA")
	}

	publicKey := privateKeyECDSA.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return "", errors.New("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	address := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()
	return address, nil
}
func (c *Web3Client) GetTransactionReceipt(ctx context.Context, txHash string) (*types.Receipt, error) {
	hash := common.HexToHash(txHash)
	return c.client.TransactionReceipt(ctx, hash)
}

func (c *Web3Client) TransferFromNativeWithNonce(ctx context.Context, to *sql.Wallet, amount *big.Int, nonce uint64) (string, error) {
	_ = common.HexToAddress(config.MasterWalletAddress)
	toAddress := common.HexToAddress(to.Address)

	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", errors.Wrap(err, "failed to get gas price")
	}

	gasPriceBuffered := new(big.Int).Mul(gasPrice, big.NewInt(200))
	gasPriceBuffered.Div(gasPriceBuffered, big.NewInt(100))
	gasPriceBuffered.Add(gasPriceBuffered, big.NewInt(1_000_000_000))

	gasLimit := uint64(210001)
	tx := types.NewTransaction(nonce, toAddress, amount, gasLimit, gasPriceBuffered, nil)

	chainID, err := c.client.NetworkID(ctx)
	if err != nil {
		return "", errors.Wrap(err, "failed to get network id")
	}

	privateKeyBytes := common.FromHex(normalizePrivateKey(config.MasterWalletPrivateKey))
	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return "", errors.Wrap(err, "failed to convert private key to ECDSA")
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return "", errors.Wrap(err, "failed to sign transaction")
	}

	err = c.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return "", errors.Wrap(err, "failed to send transaction")
	}

	return signedTx.Hash().Hex(), nil
}
func (c *Web3Client) TransferFromNative(ctx context.Context, to *sql.Wallet, amount *big.Int) error {
	fromAddress := common.HexToAddress(config.MasterWalletAddress)
	toAddress := common.HexToAddress(to.Address)

	nonce, err := c.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return errors.Wrap(err, "failed to get nonce")
	}
	// nonce = nonce - 1

	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to get gas price")
	}

	gasPriceBuffered := new(big.Int).Mul(gasPrice, big.NewInt(200))
	gasPriceBuffered.Div(gasPriceBuffered, big.NewInt(100))
	gasPriceBuffered.Add(gasPriceBuffered, big.NewInt(1_000_000_000))

	gasLimit := uint64(210001)
	tx := types.NewTransaction(nonce, toAddress, amount, gasLimit, gasPriceBuffered, nil)
	chainID, err := c.client.NetworkID(context.Background())
	if err != nil {
		return errors.Wrap(err, "failed to get network id")
	}

	log.Infof("private key: %s", config.MasterWalletPrivateKey)
	privateKeyBytes := common.FromHex(normalizePrivateKey(config.MasterWalletPrivateKey))
	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return errors.Wrap(err, "failed to convert private key to ECDSA")
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return errors.Wrap(err, "failed to sign transaction")
	}

	err = c.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return errors.Wrap(err, "failed to send transaction")
	}

	log.Infof("Sending transaction %s", signedTx.Hash().Hex())

	// wait for tx to be mined
	for {
		receipt, err := c.client.TransactionReceipt(ctx, signedTx.Hash())
		if err != nil {
			log.Errorf("failed to get transaction receipt: %v", err)
			time.Sleep(13 * time.Second)
			continue
		}

		if receipt != nil {
			break
		}

		log.Infof("waiting for transaction to be mined......")
		time.Sleep(13 * time.Second)
	}

	return nil
}

func (c *Web3Client) TransferETH(ctx context.Context, from *sql.Wallet, to *sql.Wallet, amount *big.Int) error {
	fromAddress := common.HexToAddress(from.Address)
	toAddress := common.HexToAddress(to.Address)

	nonce, err := c.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return errors.Wrap(err, "failed to get nonce")
	}
	// nonce = nonce - 1

	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to get gas price")
	}
	gasPriceBuffered := new(big.Int).Mul(gasPrice, big.NewInt(200))
	gasPriceBuffered.Div(gasPriceBuffered, big.NewInt(100))
	gasPriceBuffered.Add(gasPriceBuffered, big.NewInt(1_000_000_000))

	gasLimit := uint64(210001)
	tx := types.NewTransaction(nonce, toAddress, amount, gasLimit, gasPriceBuffered, nil)

	chainID, err := c.client.NetworkID(context.Background())
	if err != nil {
		return errors.Wrap(err, "failed to get network id")
	}

	privateKeyBytes := common.FromHex(normalizePrivateKey(from.PrivateKey))
	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return errors.Wrap(err, "failed to convert private key to ECDSA")
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return errors.Wrap(err, "failed to sign transaction")
	}

	err = c.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return errors.Wrap(err, "failed to send transaction")
	}

	log.Infof("Sending transaction %s from=%s to=%s amount=%d", signedTx.Hash().Hex(), from.Address, to.Address, amount)

	// wait for tx to be mined
	for {
		receipt, err := c.client.TransactionReceipt(ctx, signedTx.Hash())
		if err != nil {
			log.Debugf("failed to get transaction receipt: %v", err)
			time.Sleep(3 * time.Second)
			continue
		}

		if receipt != nil {
			break
		}

		log.Debugf("waiting for transaction to be mined......")
		time.Sleep(3 * time.Second)
	}

	return nil
}

func (c *Web3Client) TransferERC20(ctx context.Context, token string, from *sql.Wallet, to string, amount *big.Int) error {
	tokenAddress := common.HexToAddress(token)
	fromAddress := common.HexToAddress(from.Address)
	toAddress := common.HexToAddress(to)

	nonce, err := c.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return errors.Wrap(err, "failed to get nonce")
	}

	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to get gas price")
	}
	gasPriceBuffered := new(big.Int).Mul(gasPrice, big.NewInt(200))
	gasPriceBuffered.Div(gasPriceBuffered, big.NewInt(100))
	gasPriceBuffered.Add(gasPriceBuffered, big.NewInt(1_000_000_000))

	gasLimit := uint64(210001)
	chainID, err := c.client.NetworkID(context.Background())
	if err != nil {
		return errors.Wrap(err, "failed to get network id")
	}

	transferFnSignature := []byte("transfer(address,uint256)")
	hash := sha3.NewLegacyKeccak256()
	hash.Write(transferFnSignature)
	methodID := hash.Sum(nil)[:4]
	// fmt.Println(hexutil.Encode(methodID)) // 0xa9059cbb

	paddedAddress := common.LeftPadBytes(toAddress.Bytes(), 32)
	// fmt.Println(hexutil.Encode(paddedAddress)) // 0x0000000000000000000000004592d8f8d7b001e72cb26a73e4fa1806a51ac79d
	paddedAmount := common.LeftPadBytes(amount.Bytes(), 32)
	// fmt.Println(hexutil.Encode(paddedAmount)) // 0x00000000000000000000000000000000000000000000003635c9adc5dea00000

	var data []byte
	data = append(data, methodID...)
	data = append(data, paddedAddress...)
	data = append(data, paddedAmount...)

	privateKeyBytes := common.FromHex(normalizePrivateKey(from.PrivateKey))
	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return errors.Wrap(err, "failed to convert private key to ECDSA")
	}

	value := big.NewInt(0) // in wei (0 eth)
	tx := types.NewTransaction(nonce, tokenAddress, value, gasLimit, gasPriceBuffered, data)

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return errors.Wrap(err, "failed to sign transaction")
	}

	url := ""
	// if network == "ETH" {
	// 	url = "https://etherscan.io"
	// } else if network == "BSC" {
	// 	url = "https://bscscan.com"
	// }
	log.Infof("Sending transaction url: %s", fmt.Sprintf("%s/tx/%s", url, signedTx.Hash().Hex()))

	err = c.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return errors.Wrap(err, "failed to send transaction")
	}

	// wait for tx to be mined
	for {
		receipt, err := c.client.TransactionReceipt(ctx, signedTx.Hash())
		if err != nil {
			log.Debugf("failed to get transaction receipt: %v", err)
			time.Sleep(3 * time.Second)
			continue
		}

		if receipt != nil {
			break
		}

		log.Infof("waiting for transaction to be mined......")
		time.Sleep(5 * time.Second)
	}

	return nil
}

func (c *Web3Client) GenerateSignedETHTransfer(ctx context.Context, from *sql.Wallet, to *sql.Wallet, amount *big.Int) (string, *types.Transaction, error) {
	fromAddress := common.HexToAddress(from.Address)
	toAddress := common.HexToAddress(to.Address)

	nonce, err := c.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to get nonce")
	}

	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to get gas price")
	}
	gasPriceBuffered := new(big.Int).Mul(gasPrice, big.NewInt(200))
	gasPriceBuffered.Div(gasPriceBuffered, big.NewInt(100))
	gasPriceBuffered.Add(gasPriceBuffered, big.NewInt(1_000_000_000))

	gasLimit := uint64(210001)
	tx := types.NewTransaction(nonce, toAddress, amount, gasLimit, gasPriceBuffered, nil)

	chainID, err := c.client.NetworkID(context.Background())
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to get network id")
	}

	privateKeyBytes := common.FromHex(normalizePrivateKey(from.PrivateKey))
	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to convert private key to ECDSA")
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to sign transaction")
	}

	bin, err := signedTx.MarshalBinary()
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to marshal transaction")
	}

	return "0x" + common.Bytes2Hex(bin), signedTx, nil
}

func (c *Web3Client) SendRawTransaction(ctx context.Context, txHex string) error {
	var result string
	if err := c.client.Client().CallContext(ctx, &result, "eth_sendRawTransaction", txHex); err != nil {
		return errors.Wrap(err, "failed to send raw transaction")
	}
	log.Debugf("sent raw tx %s", result)
	return nil
}

func (c *Web3Client) PendingNonce(ctx context.Context, address string) (uint64, error) {
	addr := common.HexToAddress(address)
	nonce, err := c.client.PendingNonceAt(ctx, addr)
	if err != nil {
		return 0, errors.Wrap(err, "failed to get pending nonce")
	}
	return nonce, nil
}

func (c *Web3Client) GenerateSignedETHTransferWithNonce(ctx context.Context, from *sql.Wallet, to *sql.Wallet, amount *big.Int, nonce uint64) (string, *types.Transaction, error) {
	_ = common.HexToAddress(from.Address)
	toAddress := common.HexToAddress(to.Address)

	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to get gas price")
	}

	gasPriceBuffered := new(big.Int).Mul(gasPrice, big.NewInt(200))
	gasPriceBuffered.Div(gasPriceBuffered, big.NewInt(100))
	gasPriceBuffered.Add(gasPriceBuffered, big.NewInt(1_000_000_000))

	gasLimit := uint64(210001)
	tx := types.NewTransaction(nonce, toAddress, amount, gasLimit, gasPriceBuffered, nil)

	chainID, err := c.client.NetworkID(context.Background())
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to get network id")
	}

	privateKeyBytes := common.FromHex(normalizePrivateKey(from.PrivateKey))
	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to convert private key to ECDSA")
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to sign transaction")
	}

	bin, err := signedTx.MarshalBinary()
	if err != nil {
		return "", nil, errors.Wrap(err, "failed to marshal transaction")
	}

	return "0x" + common.Bytes2Hex(bin), signedTx, nil
}

func normalizePrivateKey(pk string) string {
	// Remove 0x prefix if present
	pk = strings.TrimPrefix(pk, "0x")

	// Pad with leading zeros if too short
	if len(pk) < 64 {
		pk = strings.Repeat("0", 64-len(pk)) + pk
	}

	// Truncate if too long
	if len(pk) > 64 {
		pk = pk[len(pk)-64:]
	}

	return "0x" + pk
}
