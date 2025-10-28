package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/schema"
)

type AgentCallback struct {
	callbacks.HandlerBuilder
}

func (cb *AgentCallback) OnStart(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
	logger.Info("=========[OnStart]=========")
	inputStr, _ := json.MarshalIndent(input, "", "  ")
	logger.Info("[OnStart]", "name", info.Name)
	logger.Info(string(inputStr))
	return ctx
}

func (cb *AgentCallback) OnEnd(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
	logger.Info("=========[OnEnd]=========")
	outputStr, _ := json.MarshalIndent(output, "", "  ")
	logger.Info("[OnEnd]", "name", info.Name)
	logger.Info(string(outputStr))
	return ctx
}

func (cb *AgentCallback) OnError(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
	logger.Info("=========[OnError]=========")
	logger.Error("[OnError]", "name", info.Name, "error", err)
	return ctx
}

func (cb *AgentCallback) OnEndWithStreamOutput(ctx context.Context, info *callbacks.RunInfo,
	output *schema.StreamReader[callbacks.CallbackOutput]) context.Context {

	go func() {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("[OnEndStream] panic err", "error", err)
			}
		}()

		defer output.Close()

		logger.Info("=========[OnEndStream]=========")
		for {
			frame, err := output.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				logger.Error("internal error", "error", err)
				return
			}

			s, _ := json.Marshal(frame)
			logger.Info("[OnEndStream]", "name", info.Name, "output", string(s))
		}
	}()
	return ctx
}

func (cb *AgentCallback) OnStartWithStreamInput(ctx context.Context, info *callbacks.RunInfo,
	input *schema.StreamReader[callbacks.CallbackInput]) context.Context {
	defer input.Close()
	return ctx
}
