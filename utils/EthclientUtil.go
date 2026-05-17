package utils

import (
	"context"
	"goEthereum/config"
	"log"

	"github.com/ethereum/go-ethereum/ethclient"
)

func GetEthClient() *ethclient.Client {
	config := config.GetConfig()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := ethclient.DialContext(ctx, config.Eth.RpcUrl)
	if err != nil {
		log.Fatalf("连接网络失败: %v", err)
	}
	return client
}

func GetEthWssClient() *ethclient.Client {
	config := config.GetConfig()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := ethclient.DialContext(ctx, config.Eth.Wss)
	if err != nil {
		log.Fatalf("连接网络失败: %v", err)
	}
	return client
}

// func ParseBlock(block *ethclient.BlockWithTransactions) map[string]interface{} {

// }
