package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/spf13/viper"
)

type Config struct {
	AnthropicAPIKey string `mapstructure:"ANTHROPIC_API_KEY"`
	ModelID         string `mapstructure:"MODEL_ID"`
	BaseURL         string `mapstructure:"ANTHROPIC_BASE_URL"`
}

var (
	CONFIG Config
	SYSTEM []anthropic.TextBlockParam
)

func init() {
	v := viper.New()
	v.SetConfigFile(".env") // 指定文件
	v.SetConfigType("env")  // 指定格式

	if err := v.ReadInConfig(); err != nil {
		fmt.Printf("读取失败: %s\n", err)
	}

	// 核心步骤：将配置直接映射到结构体
	if err := v.Unmarshal(&CONFIG); err != nil {
		fmt.Printf("解析失败: %s\n", err)
	}
	if CONFIG.BaseURL == "" {
		CONFIG.BaseURL = "https://api.anthropic.com"
	}
	if CONFIG.ModelID == "" {
		CONFIG.ModelID = anthropic.ModelClaudeOpus4_6
	}
	if CONFIG.AnthropicAPIKey == "" {
		panic("ANTHROPIC_API_KEY is not set")
	}
	fmt.Printf("CONFIG: %+v\n", CONFIG)

	SYSTEM = buildSystemPrompt()
}

func buildSystemPrompt() []anthropic.TextBlockParam {
	wd, err := os.Getwd()
	if err != nil {
		panic(err.Error())
	}

	return []anthropic.TextBlockParam{
		{
			Text: fmt.Sprintf("You are a coding agent working in %s. Use bash to solve tasks. Act, don't explain.", wd),
		},
	}
}

func main() {
	history := []anthropic.MessageParam{}
	client := anthropic.NewClient(
		option.WithAPIKey(CONFIG.AnthropicAPIKey),
		option.WithBaseURL(CONFIG.BaseURL),
	)
	reader := bufio.NewReader(os.Stdin)
	for {
		// 1. 先打印带颜色的提示符（不换行）
		fmt.Print("\033[36mlearn-cc-go >> \033[0m")

		// 2. 读取直到换行符
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取错误:", err)
			break
		}

		// 3. 去掉末尾的换行符和空格
		query := strings.TrimSpace(input)

		// 4. 退出条件检查
		if query == "exit" || query == "quit" || query == "q" || query == "" {
			break
		}
		history = append(history, anthropic.NewUserMessage(anthropic.NewTextBlock(query)))
		history = agentLoop(&client, history)
	}

}

func agentLoop(client *anthropic.Client, history []anthropic.MessageParam) []anthropic.MessageParam {
	message, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
		Messages:  history,
		MaxTokens: 8000,
		Model:     CONFIG.ModelID,
		System:    SYSTEM,
	})
	if err != nil {
		panic(err.Error())
	}
	content, _ := json.Marshal(message.Content)
	fmt.Printf("%s\n", string(content))
	return append(history, message.ToParam())
}
