# Audio Current State

This document describes how `assistant-bot` handles audio in the current checked-out worktree.

Scope:
- Telegram ingestion path only
- Current implementation in `cmd/main.go`, `pkg/config/config.go`, and `pkg/handler/handler.go`
- Current test and doc drift where it affects audio readiness

## Summary

`assistant-bot` currently supports two Telegram input types:

1. `telebot.OnVoice`
2. `telebot.OnAudio`

Both flows download the Telegram file to local disk, read it back into memory, forward it to an external HTTP webhook, parse a JSON response, and send the returned text back to the Telegram user.

The implementation is functional for simple webhook-based transcription, but it is still a thin pass-through layer:

- no transcoding
- no codec validation
- no format normalization
- no persistent storage
- no retry logic

## Runtime Wiring

The application starts a Telegram bot with long polling, not Telegram webhooks.

- `cmd/main.go` creates the bot with `telebot.LongPoller`
- `cmd/main.go` registers:
  - `telebot.OnVoice -> HandleVoice`
  - `telebot.OnAudio -> HandleAudio`

Relevant configuration:

- `BOT_TOKEN`
- `WEBHOOK`
- `TRANSCRIPTION_WEBHOOK`
- `WHITE_LIST`
- `BLACK_LIST` (optional in config, not required)

## End-to-End Flow

| Telegram type | Handler | Temp filename | Downstream endpoint | Request format | Expected response |
| --- | --- | --- | --- | --- | --- |
| Voice note | `HandleVoice` | `./<fileID>.ogg` | `WEBHOOK` (`calendarWebhook`) | Raw request body, `Content-Type: audio/ogg` | JSON array with first item containing `text` |
| Audio file | `HandleAudio` | `./<fileID><ext>` | `TRANSCRIPTION_WEBHOOK` | `multipart/form-data` with file field `data` | JSON array with first item containing `text` |

Both handlers enforce whitelist/blacklist checks before processing.

## Voice Notes

`HandleVoice` is the path for Telegram voice notes.

Current behavior:

1. Reads `c.Message().Voice.FileID`
2. Saves the Telegram download as `./<fileID>.ogg`
3. Reads the whole file into memory with `os.ReadFile`
4. Sends the bytes directly to `WEBHOOK`
5. Uses HTTP content type `audio/ogg`
6. Expects a JSON response shaped like:

```json
[
  {
    "text": "transcribed text"
  }
]
```

7. Sends the returned `text` back to the Telegram user as a single message
8. Deletes the temporary `.ogg` file

Important details:

- The code assumes the voice note is `.ogg`
- There is no transcoding from Telegram voice data into another canonical format
- The webhook name is `calendarWebhook`, but the response handling is transcription-oriented
- Long transcript splitting is not used here, so a very long transcript can exceed Telegram's message limit

## Audio Files

`HandleAudio` is the path for Telegram audio attachments.

Current behavior:

1. Reads `c.Message().Audio.FileID`
2. Derives the file extension from `c.Message().Audio.FileName`
3. Lowercases the extension
4. Falls back to `.mp3` if the filename is empty or has no extension
5. Saves the download as `./<fileID><ext>`
6. Reads the whole file into memory with `os.ReadFile`
7. Sends the bytes to `TRANSCRIPTION_WEBHOOK` as `multipart/form-data`
8. Uses form field name `data`
9. Preserves the original filename when present, otherwise synthesizes `audio<ext>`
10. Expects the same JSON response shape as the voice flow
11. Sends the returned text back to Telegram
12. Splits replies longer than 4096 characters into chunks with a 1 second pause between sends
13. Deletes the temporary local file

## Audio Format Handling

### What Is Explicitly Ready

Voice notes:

- Telegram `OnVoice`
- Treated as `.ogg`
- Forwarded as `audio/ogg`

Audio files:

- Any Telegram `OnAudio` file that arrives with a filename
- The code preserves the file extension as metadata only
- Tested extension handling covers:
  - `.mp3`
  - `.wav`
  - `.flac`
  - `.m4a`
  - `.ogg`

### What "Supported Format" Means Right Now

For `OnAudio`, the bot does not actually decode or validate the audio format.

Current behavior is:

- infer extension from filename
- download opaque bytes
- forward those bytes unchanged to the transcription webhook

That means:

- known extensions are not specially handled beyond naming
- unknown extensions are not rejected
- MIME type is not derived from the file contents
- codec/container compatibility is delegated entirely to the downstream webhook

### Outbound Formats

Voice flow outbound request:

- HTTP `POST`
- body is raw audio bytes
- header: `Content-Type: audio/ogg`

Audio flow outbound request:

- HTTP `POST`
- body is `multipart/form-data`
- file field name: `data`
- filename: original filename or `audio<ext>`
- multipart file part is created with Go's `CreateFormFile`, which uses `application/octet-stream` for the file part

Response contract for both flows:

```json
[
  {
    "text": "..."
  }
]
```

The bot only uses the first array item and only the `text` field.

## Operational Readiness

What is ready now:

- Telegram polling bot startup
- Voice note ingestion
- Audio file ingestion
- Local temporary file lifecycle
- Forwarding to external webhook services
- User-facing error replies
- Structured logging around file IDs, user IDs, and webhook calls
- Long-text chunking for `OnAudio`

Container/runtime notes:

- The container runs with a read-only root filesystem
- `docker-compose.yml` adds `tmpfs` mounts for `/tmp` and `/app`
- Because files are downloaded into the working directory, writable `/app` is currently required for audio processing

## Current Gaps And Risks

### Product and Integration Gaps

- Voice and audio use different downstream endpoints and different request formats
- `WEBHOOK` is named like a calendar integration but is currently used as the voice-note destination
- The bot returns text only; it does not return processed audio, summaries, or structured metadata
- Only `OnVoice` and `OnAudio` are handled
- Audio sent as other Telegram message types, such as generic document uploads, is not handled here

### Format and Processing Gaps

- No transcoding to WAV, PCM, Opus, or any other canonical format
- No sample-rate normalization
- No MIME sniffing
- No file signature validation
- No codec/container validation before upload
- No maximum duration or file-size enforcement in the handler

### Reliability Gaps

- Both handlers read the entire file into memory after downloading it to disk
- Neither webhook path checks HTTP status before trying to parse the body
- The JSON response contract is rigid and will fail if the webhook returns another shape
- `HandleVoice` sends the transcript as one Telegram message and does not chunk long responses
- There is no retry or backoff on webhook failures

## Verification State

Current test status is not fully healthy.

`go test ./...` in `assistant-bot` currently fails because `pkg/handler/handler_test.go` still calls `handler.New(...)` with the old argument list and does not pass the new `blacklist` parameter.

Implication:

- core packages like `pkg/bot`, `pkg/config`, `pkg/health`, and `pkg/testutil` still test cleanly
- `pkg/handler` does not currently compile under tests
- the documented audio behavior reflects the checked-out implementation, but the handler test suite is behind the code

## Readiness Assessment

The current audio stack is ready for a controlled setup where:

- Telegram is the only ingress
- downstream services already understand the current request shapes
- the transcription webhook is responsible for real format support

It is not yet a generalized or hardened audio ingestion layer. The missing pieces are format normalization, better contract enforcement, stronger response handling, and test coverage that matches the current handler API.
