package main

import (
	"goEthereum/config"
	controller "goEthereum/controller"

	"github.com/gin-gonic/gin"
)

func main() {

	//连接区块链网络
	//查询指定区块号的区块信息，包括区块的哈希、时间戳、交易数量等。
	// 使用 ethclient 连接到 Sepolia 测试网络。
	// 构造一笔简单的以太币转账交易，指定发送方、接收方和转账金额。
	// 对交易进行签名，并将签名后的交易发送到网络。
	// 输出交易的哈希值

	// 编写智能合约
	// 使用 Solidity 编写一个简单的智能合约，例如一个计数器合约。
	// 编译智能合约，生成 ABI 和字节码文件。
	// 使用 abigen 生成 Go 绑定代码
	// 安装 abigen 工具。
	// 使用 abigen 工具根据 ABI 和字节码文件生成 Go 绑定代码。
	// 使用生成的 Go 绑定代码与合约交互
	// 编写 Go 代码，使用生成的 Go 绑定代码连接到 Sepolia 测试网络上的智能合约。
	// 调用合约的方法，例如增加计数器的值。
	// 输出调用结果。
	config.LoadConfig()

	r := gin.Default()

	r.POST("/getBlockInfo", controller.GetBlockInfo)

	r.POST("/sendTransaction", controller.SendTransaction)

	r.POST("/abiCall", controller.AbiCall)

	go controller.SubscribeLogs()

	r.Run(":8080")
}
