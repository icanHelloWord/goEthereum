package Controller

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"goEthereum/config"
	"goEthereum/sol"
	"goEthereum/utils"
	"log"
	"net/http"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gin-gonic/gin"
)

func AbiCall(c *gin.Context) {
	client := utils.GetEthClient()
	defer client.Close()
	address := common.HexToAddress(c.Query("contractAddress"))
	// address := common.HexToAddress("0x79C87738565C232c7fe3fBa87DcC16B85478d17c")
	instance, err := sol.NewCounter(address, client)

	config := config.GetConfig()
	privateKey, err := crypto.HexToECDSA(config.Sender.PrivateKey)
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// gasPrice, err := client.SuggestGasPrice(context.Background())
	// if err != nil {
	// 	log.Fatal(err)
	// }
	chainID, _ := client.ChainID(context.Background())
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	// auth.Nonce = big.NewInt(int64(nonce))
	// auth.Value = big.NewInt(0)     // in wei
	// auth.GasLimit = uint64(300000) // in units
	// auth.GasPrice = gasPrice
	auth.From = fromAddress
	// 调用合约方法
	txn, err := instance.Inc(auth)
	if err != nil {
		log.Fatal(err)
	}
	opts := &bind.CallOpts{}
	num, err := instance.X(opts)

	if err != nil {
		log.Fatal(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"count": num,
		"txn":   txn,
	})
}

func SubscribeLogs() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	//获取wss客户端
	client := utils.GetEthWssClient()
	defer client.Close()

	// address := common.HexToAddress(c.Query("contractAddress"))
	address := common.HexToAddress("0x79C87738565C232c7fe3fBa87DcC16B85478d17c")

	// instance, err := sol.NewCounter(address, client)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	filterer, err := sol.NewCounterFilterer(address, client)
	if err != nil {
		log.Fatal("创建过滤器失败:", err)
	}
	// filterQuery := ethereum.FilterQuery{
	// 	Addresses: []common.Address{address},
	// }

	logs := make(chan *sol.CounterIncrement, 10)
	opts := &bind.WatchOpts{Context: ctx, Start: nil}

	sub, err := filterer.WatchIncrement(opts, logs)
	defer sub.Unsubscribe()
	// subscription, err := client.SubscribeFilterLogs(context.Background(), filterQuery, logs)
	if err != nil {
		log.Fatal("订阅失败:", err)
	}

	fmt.Println("订阅已启动，等待 Increment 事件...")
	for {
		select {
		case err := <-sub.Err():
			fmt.Println("Subscription error:", err)
		case log := <-logs:
			fmt.Printf("触发 Increment 事件: by = %s\n", log.By.String())
		}
	}
}
