# Testing Documentation

This document describes the testing strategy and coverage for the Assistant Bot project.

## Test Structure

```
assistant-bot/
├── pkg/
│   ├── bot/
│   │   ├── bot.go
│   │   └── bot_test.go
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go
│   ├── handler/
│   │   ├── handler.go
│   │   └── handler_test.go
│   ├── health/
│   │   ├── health.go
│   │   └── health_test.go
│   └── testutil/
│       ├── testutil.go
│       └── testutil_test.go
```

## Running Tests

### All Tests
```bash
make test
```

### With Coverage
```bash
make test-coverage
```

### With Race Detection
```bash
go test -race ./...
```

### Specific Package
```bash
go test -v ./pkg/handler
```

## Coverage Report

### Overall Coverage: 43.6%

| Package | Coverage | Status |
|---------|----------|--------|
| `pkg/config` | 100.0% | ✅ Excellent |
| `pkg/health` | 76.7% | ✅ Good |
| `pkg/bot` | 75.0% | ✅ Good |
| `pkg/testutil` | 74.6% | ✅ Good |
| `pkg/handler` | 28.0% | ⚠️ Needs Improvement |
| `cmd` | 0.0% | ⚠️ Integration tests needed |

## Test Categories

### 1. Unit Tests

#### Config Package (`pkg/config/config_test.go`)
- ✅ Environment variable loading
- ✅ Required field validation
- ✅ Default values
- ✅ Custom configuration

**Tests:**
- `TestNew_Success` - Valid configuration loading
- `TestNew_WithCustomHealthCheckPort` - Custom port configuration
- `TestNew_MissingRequiredFields` - Validation of required fields

#### Bot Package (`pkg/bot/bot_test.go`)
- ✅ Bot initialization
- ✅ Invalid token handling
- ✅ Logger assignment

**Tests:**
- `TestNew_InvalidToken` - Error handling for invalid tokens
- `TestNew_ValidLogger` - Logger initialization
- `TestBot_Structure` - Struct field verification

#### Handler Package (`pkg/handler/handler_test.go`)
- ✅ Handler initialization
- ✅ Audio extension detection
- ✅ Webhook communication
- ✅ Error handling
- ✅ File cleanup

**Tests:**
- `TestNew` - Handler creation
- `TestGetAudioExtension` - File extension parsing
- `TestSendToTranscriptionWebhook_Success` - Successful webhook calls
- `TestSendToTranscriptionWebhook_EmptyResponse` - Empty response handling
- `TestSendToTranscriptionWebhook_InvalidJSON` - JSON parsing errors
- `TestSendToTranscriptionWebhook_MissingTextField` - Missing field handling
- `TestHandler_FileCleanup` - File cleanup verification
- `TestSendLongMessage_ShortMessage` - Short message handling
- `TestSendLongMessage_LongMessage` - Message chunking

#### Health Package (`pkg/health/health_test.go`)
- ✅ Health check initialization
- ✅ Ready state management
- ✅ HTTP endpoints
- ✅ Concurrent access

**Tests:**
- `TestNew` - Health check creation
- `TestSetReady` - Ready state toggling
- `TestLivenessHandler` - Liveness probe endpoint
- `TestReadinessHandler_Ready` - Readiness when ready
- `TestReadinessHandler_NotReady` - Readiness when not ready
- `TestHealthHandler_Healthy` - Full health response
- `TestHealthHandler_NotReady` - Unhealthy state
- `TestHealthHandler_UptimeIncreases` - Uptime calculation
- `TestHealthCheck_ConcurrentAccess` - Thread safety
- `TestHealthCheck_MultipleHandlersConcurrently` - Concurrent requests

#### Test Utilities Package (`pkg/testutil/testutil_test.go`)
- ✅ Logger creation
- ✅ Temporary file handling
- ✅ Mock HTTP servers
- ✅ Environment variable management
- ✅ Assertion helpers

**Tests:**
- `TestCreateTestLogger` - No-op logger creation
- `TestCreateDevelopmentLogger` - Development logger
- `TestCreateTempFile` - Temporary file management
- `TestMockSuccessWebhook` - Mock success responses
- `TestMockErrorWebhook` - Mock error responses
- `TestSetEnv` - Single environment variable
- `TestSetMultipleEnv` - Multiple environment variables
- `TestAssertNoError` - Error assertion
- `TestAssertError` - Error expectation
- `TestAssertEqual` - Equality assertion
- `TestAssertNotEqual` - Inequality assertion
- `TestAssertTrue` - Boolean true assertion
- `TestAssertFalse` - Boolean false assertion

### 2. Integration Tests

Currently not implemented. Future additions should include:
- End-to-end Telegram bot flow
- Real webhook integration
- Docker container testing
- Health check endpoint integration

### 3. Performance Tests

Currently not implemented. Consider adding:
- Concurrent message processing
- Memory usage under load
- File cleanup efficiency
- Webhook timeout behavior

## Test Helpers

The `testutil` package provides reusable test utilities:

### Logger Creation
```go
logger := testutil.CreateTestLogger() // No-op logger
logger := testutil.CreateDevelopmentLogger(t) // With output
```

### Temporary Files
```go
filename, cleanup := testutil.CreateTempFile(t, "content")
defer cleanup()
```

### Mock Servers
```go
server := testutil.MockSuccessWebhook(t, "response text")
defer server.Close()

server := testutil.MockErrorWebhook(t, http.StatusInternalServerError)
defer server.Close()
```

### Environment Variables
```go
cleanup := testutil.SetEnv(t, "KEY", "value")
defer cleanup()

cleanup := testutil.SetMultipleEnv(t, map[string]string{
    "KEY1": "value1",
    "KEY2": "value2",
})
defer cleanup()
```

### Assertions
```go
testutil.AssertNoError(t, err, "should not error")
testutil.AssertError(t, err, "should error")
testutil.AssertEqual(t, expected, actual, "values should match")
testutil.AssertTrue(t, condition, "should be true")
```

## Coverage Goals

### Short-term Goals
- [ ] Increase handler package coverage to 60%+
- [ ] Add integration tests for main.go
- [ ] Add benchmark tests for message processing

### Long-term Goals
- [ ] Achieve 80%+ overall coverage
- [ ] Add end-to-end tests with real Telegram API
- [ ] Add load testing suite
- [ ] Add chaos engineering tests

## Best Practices

### Writing Tests
1. **Use table-driven tests** for multiple scenarios
2. **Clean up resources** with defer statements
3. **Use test helpers** from testutil package
4. **Mock external dependencies** (webhooks, Telegram API)
5. **Test error paths** as thoroughly as success paths
6. **Use meaningful test names** that describe what is being tested

### Example Table-Driven Test
```go
func TestGetAudioExtension(t *testing.T) {
    tests := []struct {
        name     string
        filename string
        expected string
    }{
        {
            name:     "mp3 file",
            filename: "audio.mp3",
            expected: ".mp3",
        },
        // ... more cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := h.getAudioExtension(tt.filename)
            if result != tt.expected {
                t.Errorf("Expected %s, got %s", tt.expected, result)
            }
        })
    }
}
```

## Continuous Integration

Tests are automatically run on:
- Every push to `main` and `develop` branches
- Every pull request

See `.github/workflows/ci.yml` for the complete CI configuration.

### CI Checks
- ✅ Unit tests with race detection
- ✅ Code coverage reporting
- ✅ Linting with golangci-lint
- ✅ Build verification
- ✅ Docker image build

## Common Issues

### Race Conditions
Always run tests with the `-race` flag:
```bash
go test -race ./...
```

### Flaky Tests
If tests are flaky due to timing:
- Avoid `time.Sleep()` in tests
- Use channels and synchronization primitives
- Mock time-dependent operations

### Test Isolation
Each test should be independent:
- Clean up environment variables
- Remove temporary files
- Close HTTP servers
- Reset shared state

## Contributing

When adding new features:
1. Write tests first (TDD approach)
2. Ensure all tests pass locally
3. Verify coverage doesn't decrease
4. Update this documentation if needed

## Resources

- [Go Testing Package](https://pkg.go.dev/testing)
- [Table Driven Tests](https://go.dev/wiki/TableDrivenTests)
- [Go Test Comments](https://go.dev/doc/comment)
- [Testify Library](https://github.com/stretchr/testify) (future consideration)
