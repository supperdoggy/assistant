# Audio Backend Integration Gap Analysis

This document compares:

- [AUDIO_CURRENT_STATE.md](/Users/maks/go/src/github.com/supperdoggy/SmartHomeServer/assistant-bot/AUDIO_CURRENT_STATE.md)
- [BE_INTEGRATION.md](/Users/maks/go/src/github.com/supperdoggy/SmartHomeServer/memo-app/plaud-v2-ios/BE_INTEGRATION.md)

The goal is to describe what would need to be built for the current `assistant-bot` audio flow to satisfy the Plaud iOS backend contract.

## Executive Summary

The gap is not just feature-level. It is architectural.

Current `assistant-bot` behavior:

- accepts Telegram `OnVoice` and `OnAudio`
- downloads a file locally
- synchronously forwards bytes to an external webhook
- expects `[{"text":"..."}]`
- immediately replies with transcript text

Target Plaud backend behavior:

- owns durable `Recording` resources
- manages upload orchestration and storage
- starts asynchronous generation runs
- tracks processing stages and UI states
- stores and serves transcript, speakers, summary, mind-map, highlights, and Ask AI data
- exposes a mobile API surface under `/v1/recordings/...`
- integrates with workers through internal callback contracts

Conclusion:

`assistant-bot` in its current form is not a near-complete backend for the Plaud app. At most, it can be reused as a small ingestion adapter or as a reference for Telegram audio capture. To satisfy `BE_INTEGRATION.md`, we would need to build a real backend service with persistence, object storage, async orchestration, richer worker contracts, and mobile-facing APIs.

## High-Level Comparison

| Area | Current state in `assistant-bot` | Target in `BE_INTEGRATION.md` | What needs to be done |
| --- | --- | --- | --- |
| Ingress model | Telegram bot only | Mobile backend serving app APIs | Add HTTP API service; make Telegram optional |
| Audio lifecycle | Download temp file, forward immediately | Create recording, upload audio, persist, generate later | Introduce durable recording lifecycle |
| Storage | No persistent audio or transcript storage | Persistent recording metadata and object storage | Add DB and object storage |
| Processing | Synchronous webhook call | Async generation run + worker callback | Add queue/orchestrator and callbacks |
| Output shape | Plain transcript text | Transcript, speakers, summary, mind-map, highlights, Ask AI | Expand worker/backend contracts and read models |
| Status model | Success/failure per request | `processingStage`, `uiStatus`, step tracking | Add state machine and progress tracking |
| Auth | Telegram whitelist/blacklist | User auth and ownership checks | Add real authn/authz |
| Client response | Reply in Telegram chat | Mobile list/detail APIs | Build `/v1/recordings` read APIs |
| Retry/delete | Not modeled | Explicit retry and delete flows | Add idempotent mutations |
| Format support | Pass-through bytes | Persistent audio asset with metadata and playback URLs | Add ingest metadata, validation, playback strategy |

## Core Architectural Changes

### 1. Split responsibilities into proper backend roles

Right now `assistant-bot` is a single edge process. The Plaud spec needs at least these roles:

1. API service
2. storage-backed recording service
3. generation orchestrator
4. worker or worker-integration layer
5. optional Telegram ingress adapter

Recommended shape:

- keep Telegram bot logic only if Telegram audio remains a product input
- move recording persistence and generation lifecycle into a separate HTTP backend
- let the backend trigger `n8n` or another worker system asynchronously

### 2. Introduce a durable `Recording` domain model

The current bot has no persistent domain object. `BE_INTEGRATION.md` requires a `Recording` with:

- base metadata
- audio asset metadata
- generation state
- transcript payload
- speaker list
- summary
- mind-map
- highlights
- Ask AI conversation metadata

Needed work:

- define DB schema for `recordings`
- define DB schema for `generation_runs`
- define DB schema for `processing_events`
- define DB schema for Ask AI conversations if chat is stateful

### 3. Move from synchronous webhook relay to async processing

Current flow:

- request arrives
- file is downloaded
- transcription webhook is called immediately
- response is parsed inline

Target flow:

1. client creates recording
2. client uploads audio
3. backend marks upload complete
4. backend creates generation run
5. backend triggers worker
6. worker calls internal callback on completion/failure
7. client polls or subscribes for updated status

Needed work:

- generation run creation
- async trigger to worker
- internal callback endpoint
- processing stage transitions
- retries and state guards

## API Surface That Must Be Added

`assistant-bot` currently exposes no recording APIs. To satisfy the spec, we need to add at least:

### Recording upload lifecycle

- `POST /v1/recordings`
- `POST /v1/recordings/{recordingId}/upload-complete`
- `GET /v1/recordings/{recordingId}/audio-url`

### Recording reads

- `GET /v1/recordings`
- `GET /v1/recordings/{recordingId}`

### Generation APIs

- `GET /v1/generation/templates`
- `GET /v1/generation/config`
- `POST /v1/recordings/{recordingId}/generate`
- `GET /v1/recordings/{recordingId}/generation-runs/{runId}`

### Transcript / speaker / highlight APIs

- `PATCH /v1/recordings/{recordingId}/speakers/{speakerId}`
- `POST /v1/recordings/{recordingId}/highlights`

### Ask AI APIs

- `GET /v1/recordings/{recordingId}/ask/prompts`
- `POST /v1/recordings/{recordingId}/ask/messages`
- `GET /v1/recordings/{recordingId}/ask/conversations/{conversationId}`

### Recovery / lifecycle APIs

- `POST /v1/recordings/{recordingId}/retry`
- `DELETE /v1/recordings/{recordingId}`

### Internal integration API

- `POST /v1/internal/transcription-callback`

## Upload and Audio Asset Changes

Current `assistant-bot` audio handling is temporary and in-memory after disk readback. The Plaud spec expects a real audio asset lifecycle.

Needed work:

- store raw audio in object storage instead of temporary local files only
- issue signed upload URLs
- track:
  - `objectKey`
  - `contentType`
  - `fileName`
  - `byteSize`
  - `durationMs`
- provide signed playback URLs or a streaming proxy
- compute `waveformPreviewPeaks`
- define how Telegram-originated files map to `sourceType`

Important implication:

The current `.ogg` and filename-extension logic is not enough. We need ingest metadata, storage metadata, and probably some validation or normalization rules before the asset enters the durable recording pipeline.

## Audio Format and Processing Work

`assistant-bot` currently treats audio largely as opaque bytes. The Plaud backend needs stronger ingest guarantees.

Needed work:

- validate uploaded media type against declared content type
- decide accepted source formats for V1
- determine whether to normalize all audio into one internal working format
- extract duration reliably during ingest
- generate waveform preview peaks
- decide whether Telegram voice notes remain stored as `.ogg` or are normalized after upload

Recommended minimum:

- accept source formats such as `m4a`, `mp3`, `wav`, and Telegram voice-note `ogg`
- preserve the original asset
- optionally create a normalized worker input asset if the transcription stack benefits from one consistent format

## Worker Contract Changes

Current webhook contract:

```json
[
  {
    "text": "..."
  }
]
```

Required worker contract from the Plaud spec is much richer.

Backend to worker trigger must include:

- `recordingId`
- `generationRunId`
- `audioUrl`
- `templateId`
- `speakerLabelsEnabled`
- `language`
- `model`
- `callbackUrl`
- `callbackToken`

Worker completion callback must return structured artifacts:

- `status`
- `language`
- `speakers`
- `highlights`
- `transcript`
- `summary`
- `mindMap`

Worker failure callback must return:

- `status`
- `stage`
- `errorCode`
- `errorMessage`

Needed work:

- replace the plain transcript webhook contract
- add callback authentication
- make callbacks idempotent by `generationRunId`
- validate callback state transitions
- persist every returned artifact

## Transcript and Derived Data Work

Current output is only a single text string. The Plaud UI needs structured transcript data.

Needed transcript work:

- full transcript text
- transcript segments
- `startMs`
- `endMs`
- `displayTimecode`
- `speakerId`
- `speakerName`
- `speakerOrdinal`
- `confidence`
- highlight linkage

Needed speaker work:

- stable speaker ids
- separate speaker list endpoint/data block
- rename support
- semantic color tokens

Needed summary work:

- structured sections, not one freeform paragraph
- action items
- decisions
- timestamp links back to transcript

Needed mind-map work:

- branch labels
- outline sections
- transcript-linked anchors where needed

Needed Ask AI work:

- prompt suggestions
- grounded responses
- transcript citations/spans per answer

## State Model and Progress Tracking

`assistant-bot` has no durable processing state beyond logs and immediate errors. The Plaud spec requires:

- internal stages:
  - `uploading`
  - `uploaded`
  - `queued`
  - `transcribing`
  - `diarizing`
  - `summarizing`
  - `mindmap_building`
  - `completed`
  - `failed_upload`
  - `failed_processing`
  - `deleted`
- public `uiStatus` values:
  - `recording_only`
  - `transcribing`
  - `ready`
  - `highlighted`
  - `failed`

Needed work:

- define state machine and legal transitions
- compute `uiStatus` from internal state
- expose progress on list/detail endpoints
- retain last error state
- store per-step statuses on `generation_runs`

## Security and Access Model Changes

Current access control is Telegram-centric:

- whitelist
- blacklist

Plaud backend needs:

- authenticated mobile users
- per-recording ownership validation
- signed upload URLs
- signed playback URLs or streaming proxy
- short-lived callback tokens
- encrypted storage
- audit-friendly processing logs

Needed work:

- add auth layer for app clients
- map recordings to application users
- secure internal callback endpoint separately from public endpoints
- ensure Telegram identities do not become the core auth model for the mobile app

## Idempotency, Retry, and Delete

Current `assistant-bot` flow has no durable retry model and no idempotent mutation strategy.

Needed work:

- idempotency keys for `POST /v1/recordings`
- idempotency for `upload-complete`
- idempotency for worker callbacks
- retry by creating a new run or safely reopening a failed run
- delete behavior that:
  - soft-deletes metadata
  - removes stored audio
  - tombstones derived assets
  - hides deleted recordings from list APIs

## Real-Time Update Strategy

Current bot UX is synchronous chat reply. Plaud app UX is asynchronous and should support processing updates.

Minimum V1:

- poll `GET /v1/recordings/{id}` every 3 to 5 seconds while processing

Better later:

- SSE or websocket updates for:
  - `recording.uploaded`
  - `generation.started`
  - `generation.stage_changed`
  - `generation.completed`
  - `generation.failed`
  - `speaker.renamed`
  - `ask.answer_ready`

## What Can Be Reused From `assistant-bot`

Reusable pieces are limited but still useful:

- basic Telegram audio ingestion logic if Telegram remains an input source
- extension inference as a small helper
- structured logging setup
- health check server pattern
- temp-file cleanup approach

What should not be treated as the core backend foundation:

- the current synchronous webhook contract
- the current plain-text-only result handling
- the current no-persistence architecture
- the current Telegram-only access model

## Recommended Implementation Phases

### Phase 1: Backend foundation

- create API service separate from the Telegram bot role
- define `recordings` and `generation_runs` persistence models
- wire object storage for audio
- implement auth and user ownership model

### Phase 2: Upload lifecycle

- implement `POST /v1/recordings`
- implement signed upload flow
- implement `upload-complete`
- persist audio metadata and waveform preview job trigger

### Phase 3: Generation orchestration

- implement `POST /v1/recordings/{id}/generate`
- create generation runs and state machine
- trigger worker with `recordingId` and `generationRunId`
- implement internal callback endpoint

### Phase 4: Structured artifact persistence

- store transcript segments
- store speakers and rename metadata
- store highlights
- store summary sections
- store mind-map sections

### Phase 5: Read APIs for the app

- implement `GET /v1/recordings`
- implement `GET /v1/recordings/{id}`
- implement playback URL endpoint
- expose prompt suggestions and generation config

### Phase 6: Recovery and UX hardening

- retry endpoint
- delete endpoint
- idempotency protections
- polling or real-time event support
- better observability and failure diagnostics

## Recommended Product/Architecture Decision

Before implementation starts, we should decide this explicitly:

1. Is `assistant-bot` supposed to become the Plaud backend?
2. Or should it remain a Telegram adapter while a new recording backend is built separately?

Recommended answer:

- build the Plaud backend as a separate recording service
- keep `assistant-bot` only as an optional ingress adapter or prototype source

Reason:

The Plaud contract is centered on persistent recording resources and mobile-facing APIs, not chat-bot request/response handling. Reusing `assistant-bot` for logging, health checks, or Telegram ingestion is reasonable. Reusing its current architecture as the primary backend would create unnecessary coupling and a large refactor path.
