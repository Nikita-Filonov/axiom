package testlogger_test

import (
	"bytes"
	"fmt"
	"log/slog"

	"github.com/Nikita-Filonov/axiom"
	"github.com/Nikita-Filonov/axiom/plugins/testlogger"
)

func omitTime(_ []string, attr slog.Attr) slog.Attr {
	if attr.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return attr
}

func ExampleWithLogger() {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{
		Level:       slog.LevelInfo,
		ReplaceAttr: omitTime,
	})).With("service", "payments")

	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLogger(logger))(cfg)
	cfg.Log(axiom.NewDebugLog("filtered"))
	cfg.Log(axiom.NewInfoLog("request sent"))
	fmt.Print(output.String())
	// Output: {"level":"INFO","msg":"request sent","service":"payments"}
}

func ExampleWithLoggerFactory() {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{ReplaceAttr: omitTime}))
	factory := func(cfg *axiom.Config) *slog.Logger {
		return logger.With("attempt", cfg.Attempt.Number)
	}
	plugin := testlogger.Plugin(testlogger.WithLoggerFactory(factory))

	// RunCase supplies a fresh Config for each attempt.
	for _, number := range []int{1, 2} {
		cfg := &axiom.Config{Attempt: axiom.Attempt{Number: number}}
		plugin(cfg)
		cfg.Log(axiom.NewInfoLog("started"))
	}
	fmt.Print(output.String())
	// Output:
	// level=INFO msg=started attempt=1
	// level=INFO msg=started attempt=2
}

func ExampleWithLogAttributes() {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{ReplaceAttr: omitTime}))
	cfg := &axiom.Config{}
	testlogger.Plugin(testlogger.WithLogger(logger))(cfg)

	cfg.Log(axiom.NewInfoLog(
		"response",
		testlogger.WithLogAttributes(slog.Int("status", 201), slog.Bool("cached", false)),
	))
	fmt.Print(output.String())
	// Output: {"level":"INFO","msg":"response","status":201,"cached":false}
}

func ExampleWithLogAttributeMapper() {
	requestID := axiom.NewLogKey[string]("example/http.request_id")
	requestAttributes := func(entry axiom.Log) []slog.Attr {
		id, ok := requestID.TryGet(entry)
		if !ok {
			return nil
		}
		return []slog.Attr{slog.String("request_id", id)}
	}

	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{ReplaceAttr: omitTime}))
	plugin := testlogger.Plugin(
		testlogger.WithLogger(logger),
		testlogger.WithLogAttributeMapper(requestAttributes),
	)

	cfg := &axiom.Config{}
	plugin(cfg)
	cfg.Log(axiom.NewInfoLog("started"))
	cfg.Log(axiom.NewInfoLog("response", requestID.Value("abc-123")))
	fmt.Print(output.String())
	// Output:
	// level=INFO msg=started
	// level=INFO msg=response request_id=abc-123
}

func ExampleWithStepLogs() {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{
		Level:       slog.LevelDebug,
		ReplaceAttr: omitTime,
	}))

	plugin := testlogger.Plugin(
		testlogger.WithLogger(logger),
		testlogger.WithStepLogs(),
		testlogger.WithArtefactLogs(),
	)

	cfg := &axiom.Config{}
	plugin(cfg)
	cfg.Step("Read status", func() {
		cfg.Artefact(axiom.NewTextArtefact("status", "ready"))
	})
	fmt.Print(output.String())
	// Output:
	// level=INFO msg="Read status" operation=step
	// level=DEBUG msg=ready artefact=status type=text bytes=5
}
