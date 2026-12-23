# Changelog

## [1.86.0](https://github.com/googleapis/go-genai/compare/v1.85.0...v1.86.0) (2026-12-23)


### Features

* add prompt_cache_key support to v1beta Interactions API ([092e764](https://github.com/googleapis/go-genai/commit/092e764222164cd8eec5081038c68a8e8a7d73f9))
* update discovery doc ([4e8a276](https://github.com/googleapis/go-genai/commit/4e8a2766891070a2d268279a6c9064369da69375))

## [1.85.0](https://github.com/googleapis/go-genai/compare/v1.84.0...v1.85.0) (2026-12-18)


### Features

* **interactions:** update sdk model enum ([220a1f0](https://github.com/googleapis/go-genai/commit/220a1f0b83455aa3ff17518b28794ddc37ca33dd))
* **interactions:** update sdk model enum ([6993528](https://github.com/googleapis/go-genai/commit/69935288a40619f90550b59365420fbc8614939a))

## [1.84.0](https://github.com/googleapis/go-genai/compare/v1.83.0...v1.84.0) (2026-12-16)


### Features

* expose "auto" video processing mode in Interactions API SDKs ([cc4bd24](https://github.com/googleapis/go-genai/commit/cc4bd248112b92db6695e01ca35b59830e21c6bd))


### Bug Fixes

* allow multiSpeakerVoiceConfig in Live API speechConfig ([bbe2159](https://github.com/googleapis/go-genai/commit/bbe2159bd4ba6d1a08e9aca52ecf140185869a02))

## [1.83.0](https://github.com/googleapis/go-genai/compare/v1.82.0...v1.83.0) (2026-12-15)


### Features

* add MediaProcessing.AUTO enum value for video processing ([922db3f](https://github.com/googleapis/go-genai/commit/922db3fd9c1d81e1af449d084102aa0aadca0836))
* **go:** add experimental runtime warning hook and doc comments for agents, credentials, environments, and triggers ([4201c23](https://github.com/googleapis/go-genai/commit/4201c2304e8026d81ba88d84d2d9acdb1cd2078d))
* **interactions:** update sdk model enum ([3e8ea5f](https://github.com/googleapis/go-genai/commit/3e8ea5f4d1181626fa8d5ae363ccde0cd8ea3e15))
* sync Speakeasy OpenAPI generator to v2.973.0 and regenerate SDKs ([669e122](https://github.com/googleapis/go-genai/commit/669e122dbf9ab36952bdcb27b9636103f822b048))


### Bug Fixes

* **interactions:** omit input-only cache_control from Interaction response models ([f3f42c6](https://github.com/googleapis/go-genai/commit/f3f42c69a184c1d98073c399ae66f9dc365fa71c))
* preserve ToolCall and ToolResponse parts in Chat history ([eb9bebc](https://github.com/googleapis/go-genai/commit/eb9bebc78cee1ee1f8d5ba5eaaffbd44a0bdd3f4))
* Report the HTTP status when the Live API WebSocket handshake is rejected ([39ea4d8](https://github.com/googleapis/go-genai/commit/39ea4d818e529997073c07692dac5d8e9cd8ccb5))
* validate URL path parameters in template formatting, Files, and downloadMedia ([5f4fcf0](https://github.com/googleapis/go-genai/commit/5f4fcf05e2d0533830799dcc90796423d662d707))

## [1.82.0](https://github.com/googleapis/go-genai/compare/v1.81.0...v1.82.0) (2026-12-09)


### Features

* Add language_code to AudioTranscription and WordInfo ([b73f986](https://github.com/googleapis/go-genai/commit/b73f986cda4530528108ceab662e30860da2c474))
* expose `Agent.environment`, `Agent.environment_id`, and `AgentEnvironment` in the GenAI SDKs ([f0cc4aa](https://github.com/googleapis/go-genai/commit/f0cc4aa30ed99f81457d78aff5bdf398f434fc10))
* expose cache_control on GenerateContentConfig ([e28bd23](https://github.com/googleapis/go-genai/commit/e28bd23d777cabea97f3558cfd31fa95e9e95922))
* **interactions:** add request-level cache_control (mode = off) support ([2224db7](https://github.com/googleapis/go-genai/commit/2224db7bc4e6bea3364eaa8fb8caa9247ac85550))
* update discovery doc ([ea7c1e1](https://github.com/googleapis/go-genai/commit/ea7c1e16f2b3146dd1729e3c4ca3fa23d7b0ab17))


### Bug Fixes

* **tokenizer:** use per-user cache directory and atomic writes for model cache ([b445c98](https://github.com/googleapis/go-genai/commit/b445c987b3b7490219c9ba464e927164c47f1834))

## [1.81.0](https://github.com/googleapis/go-genai/compare/v1.80.0...v1.81.0) (2026-12-08)


### Features

* Add `ImageConfig.background`, `ImageConfig.task` and `Part.image_metadata` ([617c330](https://github.com/googleapis/go-genai/commit/617c330336a0d262873c125baf648cc667fa3aa5))
* Add image config, metadata, and citation fields to Interactions API ([ec813b5](https://github.com/googleapis/go-genai/commit/ec813b513ee190e96b90e76dab3365beb0fc663c))
* retry HTTP 529 by default; 529 is raised as a server error, and 429 is still retried (this feature will be ready after Jan 15 2027) ([1f8502d](https://github.com/googleapis/go-genai/commit/1f8502d3de12c61119f2f8d3b00613a6d22becf1))


### Bug Fixes

* expose service_tier on GenerateContentResponseUsageMetadata ([40f9a6b](https://github.com/googleapis/go-genai/commit/40f9a6ba24a094f05cd14a059f4c9f5ae8c74264))
* preserve Candidate.finishMessage in Gemini Developer API responses ([28a1885](https://github.com/googleapis/go-genai/commit/28a188513c35e871875ce2d73b643834876a327a))
* surface backend error messages in Java and Go Interactions SDK errors ([ecccb17](https://github.com/googleapis/go-genai/commit/ecccb17b76e7569a3e2fd2e9fc2e7cc5c689854d))

## [1.80.0](https://github.com/googleapis/go-genai/compare/v1.79.1...v1.80.0) (2026-12-02)


### Features

* Add `stream_function_call_arguments` to `GenerationConfig` ([784adac](https://github.com/googleapis/go-genai/commit/784adaccaa5aa40fa04a36f20fc1d7e19509b63b))
* Add `SystemInputStep` to the Interactions API ([26a567f](https://github.com/googleapis/go-genai/commit/26a567f3f5d08d99a8cb26f2c0808fdd7ea2114b))
* Add `text_normalization` to `SpeechConfig` (Gemini API). ([3454baa](https://github.com/googleapis/go-genai/commit/3454baa68563b7ca1e4ada9e84d379d972fd3899))
* add Agent Templates (`client.agents.templates`) and `agents.update` to the GenAI SDKs ([56814c3](https://github.com/googleapis/go-genai/commit/56814c309c54ed000a02f6530a35cc2e3b28c300))
* **environments:** expose CreateEnvironmentRequest.env on the Gemini platform ([17f794c](https://github.com/googleapis/go-genai/commit/17f794c7a222f7d5756a1f4023d810b172e8f345))
* support server-side tool invocations on the Gemini platform ([449e056](https://github.com/googleapis/go-genai/commit/449e056abfa2361bf8cab21336ddda51142f2293))


### Bug Fixes

* guard nil first candidate in GenerateContentStream continuation bookkeeping ([3a2886e](https://github.com/googleapis/go-genai/commit/3a2886e8d7718d775f2d1a2d69c7a6d347f191aa)), refs [#1049](https://github.com/googleapis/go-genai/issues/1049)
* Let Close() interrupt a Next() blocked on an Interactions continuation hop ([512bd74](https://github.com/googleapis/go-genai/commit/512bd743e37582b44773bd00cc8320547330401b)), refs [#1047](https://github.com/googleapis/go-genai/issues/1047)
* send empty text on thought-signature-only Parts ([a32c6c6](https://github.com/googleapis/go-genai/commit/a32c6c68c36aaebbd26e78e231a6d49be8b7b82d)), refs [#931](https://github.com/googleapis/go-genai/issues/931)

## [1.79.1](https://github.com/googleapis/go-genai/compare/v1.79.0...v1.79.1) (2026-11-18)


### Bug Fixes

* update sdk enum ([9b0a57d](https://github.com/googleapis/go-genai/commit/9b0a57dc161dca1cc1e2d5d25615fd022f3095a5))

## [1.79.0](https://github.com/googleapis/go-genai/compare/v1.78.0...v1.79.0) (2026-11-18)


### Features

* **sdk:** Add tool retrieval and function result schemas in public SDK ([25bf4e8](https://github.com/googleapis/go-genai/commit/25bf4e82a490b9e4505a068655fd8dea4eb87ab5))


### Bug Fixes

* send SDK User-Agent and x-goog-api-client headers on the Live WebSocket handshake ([99f48a5](https://github.com/googleapis/go-genai/commit/99f48a5d2511fbd29fa7c1fbdb73c65818842ac6)), refs [#1045](https://github.com/googleapis/go-genai/issues/1045)

## [1.78.0](https://github.com/googleapis/go-genai/compare/v1.77.0...v1.78.0) (2026-11-17)


### ⚠ BREAKING CHANGES

* **Default Gemini Developer API version is now `v1` (was `v1beta`)** ([402dc81](https://github.com/googleapis/go-genai/commit/402dc815443e6eab4a7c4d11f8b4db6bdbc1a30a))
  * Clients targeting the **Gemini Developer API** (the default backend, `genai.BackendGeminiAPI`) now default to API version `v1` instead of `v1beta`.
    > **Note for Go users:** Although this default change is a runtime breaking change, we are shipping it in a minor `v1.x` release rather than `v2.0.0` as the less disruptive of the two options. In Go, a `v2` major version bump changes the module path to `google.golang.org/genai/v2`, which breaks every user and downstream library by forcing import rewrites across the ecosystem—even though no Go types or function signatures changed. Shipping in `v1.x` keeps existing imports and builds working, leaves most code unaffected, and lets anyone who needs the previous `v1beta` behavior restore it with a single config field or environment variable (see below).
  * **No effect on Gemini Enterprise (Vertex AI) defaults:** Clients using `genai.BackendVertexAI` (or `GOOGLE_GENAI_USE_VERTEXAI=true`) are **unaffected** by this default change and continue to default to `v1beta1`.
  * **Some models are not available on `v1`, notably:** the `gemini-flash-latest`, `gemini-flash-lite-latest`, and `gemini-pro-latest` aliases, some `-preview` models, and models that depend on `v1beta`-only features (such as TTS models). They exist only on `v1beta`. To keep using them, use a specific stable model version, or switch back to `v1beta` as shown below.
  * **Some APIs are not available on `v1`:** The Live API (`client.Live`), context caching (`client.Caches`), and beta platform services (`client.Agents`, `client.Decisions`, `client.Webhooks`) are served only on `v1beta` in the Gemini Developer API. To keep using them, switch back to `v1beta` as shown below.
  * **How to configure or restore the previous default via environment variable:** Set `GOOGLE_GENAI_API_VERSION` (works for both Gemini Developer API and Enterprise / Vertex AI clients when no version is set in code):
    ```sh
    # Restores the beta default ('v1beta' on Gemini Developer API, 'v1beta1' on Enterprise / Vertex AI)
    export GOOGLE_GENAI_API_VERSION=beta

    # Or set an explicit API version string on either platform (e.g. 'v1', 'v1beta', 'v1beta1')
    export GOOGLE_GENAI_API_VERSION=v1beta
    ```
  * **How to set the API version in code:** Set `APIVersion` in `HTTPOptions` (takes precedence over `GOOGLE_GENAI_API_VERSION`):
    ```go
    import (
    	"context"

    	"google.golang.org/genai"
    )

    client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
    	HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
    })
    ```

### Features

* add `gemini-omni-1.2-flash` and make it the `gemini-api video` default ([04c227d](https://github.com/googleapis/go-genai/commit/04c227d25aba061d25f17ac99e544c303f8ba0d3))
* Add `proactive_video` to `ProactivityConfig` for the Live API. ([4ac9851](https://github.com/googleapis/go-genai/commit/4ac985125e6aee2127b3ec351b4e7d80e84074b4))
* Add `source_text` to `AudioTranscriptionConfig` and `SmartTranscriptionMode`. ([2b4e897](https://github.com/googleapis/go-genai/commit/2b4e8972459b4b39819e4d12702ae1a573ccef2a))
* Add `XHIGH` and `xhigh` to `ThinkingLevel` across GenAI SDKs and CLI. ([78c23d6](https://github.com/googleapis/go-genai/commit/78c23d63f56c9ee499ad3f8edbefcb419e641651))
* add `xhigh` thinking level to Interactions ThinkingLevel ([5a3af4c](https://github.com/googleapis/go-genai/commit/5a3af4c68042aea826b014c03f8d872e97608ff2))
* Add MALFORMED_RESPONSE to FinishReason ([6ba4b48](https://github.com/googleapis/go-genai/commit/6ba4b4807e721486a535a7f6c3ad0f2fec3da84f)), refs [#2937](https://github.com/googleapis/go-genai/issues/2937)
* Add missing enum values to FinishReason and ReinforcementTuningThinkingLevel ([9517de6](https://github.com/googleapis/go-genai/commit/9517de6ac48304ba9d0aa9914dbdc1373e7c0aae))
* add the Decisions API (`client.decisions.create`) to the GenAI SDKs ([4e1c734](https://github.com/googleapis/go-genai/commit/4e1c734af6c8b549a3ff2b1fc188565752334483))
* Add tool search types to the Interactions SDKs ([f2b5eea](https://github.com/googleapis/go-genai/commit/f2b5eeab7537954aeb0ccd350971502f6f746338))
* add usage_metadata (including traffic_type) and truncated to EmbedContentResponse for Gemini Enterprise API ([850cdca](https://github.com/googleapis/go-genai/commit/850cdca5ec6131156eeadb87cb38f4fc977004fe))
* **cli:** use gemini-3.5-transcribe as default model for transcribe command ([968e135](https://github.com/googleapis/go-genai/commit/968e13580a53b19b47ee6c8f10c4f2c52da319a3))
* default Gemini API version to v1 instead of v1beta across SDKs ([402dc81](https://github.com/googleapis/go-genai/commit/402dc815443e6eab4a7c4d11f8b4db6bdbc1a30a))
* Disable GenerateVideos for Gemini API, update tests/READMEs ([9cf04de](https://github.com/googleapis/go-genai/commit/9cf04deac32f2418781170b3cd41c09abf060564))
* **environments:** introduce self-hosted BYOS mode, system_instruction, custom_config, and environment_key in SDKs and CLI ([eeafe6c](https://github.com/googleapis/go-genai/commit/eeafe6c4285395ee9ba62f5a5f1a02a1a7d168aa))
* **environments:** introduce self-hosted BYOS mode, system_instruction, custom_config, and environment_key in SDKs and CLI ([ac12b34](https://github.com/googleapis/go-genai/commit/ac12b344c9423a54dc7fb9beac45b9cf3a41cd02))
* **interactions:** add gemini-4-carbon and gemini-omni-1.2-flash to Model enum ([e08c6be](https://github.com/googleapis/go-genai/commit/e08c6bef3ff9ac8d5035725522927e91f05b11ed))
* **interactions:** add gemini-4-hydrogen to Model enum ([1b7b34c](https://github.com/googleapis/go-genai/commit/1b7b34c91612454a7cc614418f3df36f8e12fffc))
* **interactions:** add Office and OpenDocument MIME types ([36ba34e](https://github.com/googleapis/go-genai/commit/36ba34e477423db3260f320d42c7dd10cf30bf0f))
* **interactions:** expose static file processing options ([5d76cf0](https://github.com/googleapis/go-genai/commit/5d76cf06ba477a7cf04ed0b2dfee1fc1e9ee9cc5))
* **interactions:** support multimodal content in CodeExecutionResultStep.result ([0872815](https://github.com/googleapis/go-genai/commit/087281541b864840a1ff51a14d16eea23f0d8d83))
* support batch inputs and usage metadata for Gemini embedding models on Gemini Enterprise API ([c1a7aa2](https://github.com/googleapis/go-genai/commit/c1a7aa2cb272bfeea4db577cf2bce877870948da))
* support GOOGLE_GENAI_API_VERSION environment variable across SDKs ([402dc81](https://github.com/googleapis/go-genai/commit/402dc815443e6eab4a7c4d11f8b4db6bdbc1a30a))
* update discovery doc ([8653ef7](https://github.com/googleapis/go-genai/commit/8653ef7de2c5490cd7fa42578399617586adcaac))


### Bug Fixes

* do not panic on a null element in a converted response slice or a null response body ([c7c9c43](https://github.com/googleapis/go-genai/commit/c7c9c430f459994cba0d22291cfabd97080c7f37)), refs [#899](https://github.com/googleapis/go-genai/issues/899)
* **overlays:** fail CLI commands on failed interactions, redact tool headers, narrow ModelInteraction.required ([34be134](https://github.com/googleapis/go-genai/commit/34be13453949d4c12d38dab1276fe3cfb963146d))
* respect configured and default API version for Gemini API file uploads across SDKs ([da10e09](https://github.com/googleapis/go-genai/commit/da10e090599ecacb00a7e247debe6a8912ca3149))
* stop percent-encoding the Vertex resource prefix in Interactions URLs ([4348fe0](https://github.com/googleapis/go-genai/commit/4348fe0d6d37b46d1319f1309c911477a52773fc)), refs [#960](https://github.com/googleapis/go-genai/issues/960)


### Miscellaneous Chores

* set version to 1.78.0 ([bb9bfea](https://github.com/googleapis/go-genai/commit/bb9bfea417d56231d25f787e512dfe194473c5a1))

## [1.77.0](https://github.com/googleapis/go-genai/compare/v1.76.0...v1.77.0) (2026-10-29)


### Features

* Add support for continuation_token and requires_continuation status ([51d761f](https://github.com/googleapis/go-genai/commit/51d761f10a0c6198fba3672be3314edb53501839))
* add video upscale task parameter ([cab8bf7](https://github.com/googleapis/go-genai/commit/cab8bf7c11e98ae59fff764a028b4ddc39f15bd5))
* **interactions:** add AutomaticContinuation to Interactions.Create in the Go SDK ([0a6da26](https://github.com/googleapis/go-genai/commit/0a6da26714d2f7ecd48802948e80ed2c4c131f9b))
* **interactions:** declare continuation_ids on Interaction ([5b54979](https://github.com/googleapis/go-genai/commit/5b54979d4525f140a0409c095e7b88f358ef1cd7))
* support video understanding in Gemini Developer API ([5407437](https://github.com/googleapis/go-genai/commit/5407437c41c1854cb6235395b8e4abfa46be1626))


### Bug Fixes

* **interactions:** align SDK User-Agent and x-goog-api-client headers ([58187ad](https://github.com/googleapis/go-genai/commit/58187ad9eba686df700d701195b4db936784ec1e))

## [1.76.0](https://github.com/googleapis/go-genai/compare/v1.75.0...v1.76.0) (2026-10-22)


### Features

* Add `store` to `GenerateContentConfig` (Gemini Developer API only) and `labels` to `LiveConnectConfig`. ([2ca47f8](https://github.com/googleapis/go-genai/commit/2ca47f86440cb7bb02dbc874f5a9cdc8fe42f29c))
* add base_voice to PromptedVoice in GAOS SDK ([bfc9e1c](https://github.com/googleapis/go-genai/commit/bfc9e1c348b93793bac48de99321e80f459ef01b))
* Add generation_output_config to GenerateContentConfig ([6ae1299](https://github.com/googleapis/go-genai/commit/6ae1299c17e67b39b623e58302185caa8896db25))
* Add Live API in-session context updates (`send_context_update`) and types across GenAI SDKs. ([f1d0c6c](https://github.com/googleapis/go-genai/commit/f1d0c6ce6e75ad0ef9fcc8bc7c15d73b56c28a79))
* include AudioContent, DocumentContent, and VideoContent in FunctionResultSubContent ([68f1351](https://github.com/googleapis/go-genai/commit/68f13513f8cc25482383c44736f38712a50a059b))
* **interactions:** populate output_text and output media helpers in the Go SDK ([db2b842](https://github.com/googleapis/go-genai/commit/db2b842c58533634cc59e4b457b82c89ab5cad2a))
* **sdks:** enable `fixes.openSingleValueEnumsOct2026` across all SDKs ([3892a92](https://github.com/googleapis/go-genai/commit/3892a9260032c48ed1bcb9bbf6a6899b7b5e33ee))
* update discovery doc ([525f275](https://github.com/googleapis/go-genai/commit/525f275a5a7e7c475569d6df811752e178b28b79))


### Bug Fixes

* **genai:** raise mid-stream SSE errors and dropped connections consistently across SDKs; add continuation conformance tests ([9aa2634](https://github.com/googleapis/go-genai/commit/9aa2634889343d6d0b64d0d73c6a73e1e6685221))
* **interactions:** sync InteractionSseEventInteractionStatus enum with InteractionStatus ([7c129ed](https://github.com/googleapis/go-genai/commit/7c129edec2e43790405cfe9031d973c4fd4c6f0f))
* keep streamed chat turns in curated history when the stream ends with an empty chunk ([4dd02c1](https://github.com/googleapis/go-genai/commit/4dd02c11596d4ecb333cf56618097c6b4211965c)), refs [#795](https://github.com/googleapis/go-genai/issues/795)

## [1.75.0](https://github.com/googleapis/go-genai/compare/v1.74.0...v1.75.0) (2026-10-14)


### Features

* **interactions:** add gemini-4-argon to Model enum ([f8f7050](https://github.com/googleapis/go-genai/commit/f8f7050219c05206b0a7d0aab4b72e9e19c109a1))


### Bug Fixes

* clear continuation state and preserve prompt feedback when continuation hop returns no candidates ([f0c1430](https://github.com/googleapis/go-genai/commit/f0c1430ab13067edfbc1a56f0a8588b185c363bc))
* fix the grounding metadata merging for automatic continuation in generate content and generate content stream ([19689a2](https://github.com/googleapis/go-genai/commit/19689a2f60df26f143a985fb1c6af52a619eb3df))
* make continuation streams retry dropped hops, stop on prompt_feedback, and keep real errors in generate_content ([0828ad4](https://github.com/googleapis/go-genai/commit/0828ad45c7ac1dc27f0df9e55085ac4c2c39c748))

## [1.74.0](https://github.com/googleapis/go-genai/compare/v1.73.0...v1.74.0) (2026-10-13)


### Features

* accumulate streaming continuation usage metadata and expose InitialPromptTokenCount ([67c96f3](https://github.com/googleapis/go-genai/commit/67c96f328b8bd89a25f85cfecad6b927307fe0dc))
* Add `continuation_token` to the Interactions `interaction.status_update` event. ([397c14f](https://github.com/googleapis/go-genai/commit/397c14f0c3613f0d41a4da53548b57c3a5bbdf5f))
* Add a CONTINUATION_REQUIRED Interaction status ([125cd3e](https://github.com/googleapis/go-genai/commit/125cd3efb20140dddcf6284ae06c237af696b742))
* add billable token counts fields ([43c5132](https://github.com/googleapis/go-genai/commit/43c513202463ea63cdfe687daeee6cf7d2aa891a))
* Add startOffset/endOffset to Transcription and interimTranscriptTimestampEnabled to RealtimeInputConfig ([3db3beb](https://github.com/googleapis/go-genai/commit/3db3beb49453f6944af5970c6983beb2defa14c0))
* Add usage in InteractionStatusUpdate events ([ba9bb94](https://github.com/googleapis/go-genai/commit/ba9bb94e383a0c05ddf657441cb785749d974447))
* **cli:** update Speakeasy generator to v2.948.0, bump CLI to v0.4.2, and apply CLI overlay fixes ([f660ee9](https://github.com/googleapis/go-genai/commit/f660ee9fc22393ab1192eb6ad7a2f9bda2f47322))
* Support automatic continuation (long decoding) ([1f7179b](https://github.com/googleapis/go-genai/commit/1f7179b48142fffa8bc0fa6aa1a632633688b16a))


### Bug Fixes

* clear intermediate CONTINUATION FinishReason in streaming continuation ([2c08efa](https://github.com/googleapis/go-genai/commit/2c08efadeae762fa7b47151d685fcf131f56ace2))
* **genai:** deduplicate Flash and Omni descriptions in ModelOption ([1957e9c](https://github.com/googleapis/go-genai/commit/1957e9c4684682ebd330d5a50ba73bd669eeffb7))
* Raise default HTTP timeouts so long-running requests aren't killed client-side ([2e7f4aa](https://github.com/googleapis/go-genai/commit/2e7f4aac28828ce1979922365a9374dbc2c5a12b))
* resume streaming generation from the latest checkpoint continuation token on mid-stream errors or cutoffs ([3e51164](https://github.com/googleapis/go-genai/commit/3e51164726dc40c482c6862c36ea64676bcb120e))
* Update EnvironmentConfig.env schema to map keys to EnvVar or string. ([b84d964](https://github.com/googleapis/go-genai/commit/b84d9642bc7cfe357c66df891133068341db4f40))

## [1.73.0](https://github.com/googleapis/go-genai/compare/v1.72.0...v1.73.0) (2026-10-07)


### Features

* add `lyria-3.5`, `gemini-omni-1.1-flash`, and `gemini-omni-flash-preview` to Interactions `Model` enum ([0a17bc3](https://github.com/googleapis/go-genai/commit/0a17bc3e070ec7e26c5677072162486578fb418c))
* **go:** expose Voices service on genai.Client and add Voices examples ([770093f](https://github.com/googleapis/go-genai/commit/770093f72c1a01f00237cb5695d728110c19b8c1))
* Support `"allowlist": "disabled"` in environment network config. ([3a7595e](https://github.com/googleapis/go-genai/commit/3a7595eccddf2530209ac9eb044802c71c246eb0))
* support continuation_token in Interactions ([5fed937](https://github.com/googleapis/go-genai/commit/5fed9374ce1a519114650287bd99dd46f1689cd2))
* update discovery doc ([aeef05c](https://github.com/googleapis/go-genai/commit/aeef05c7b2a0c12a01051ff4e3ec005b85e57faa))


### Bug Fixes

* **gemini-api-cli:** remove unsupported 2.5 and 1.6 models from Interactions model options and CLI examples ([b1c58b2](https://github.com/googleapis/go-genai/commit/b1c58b217d7b555fcdc685eb0ec5e3b2b236384a))

## [1.72.0](https://github.com/googleapis/go-genai/compare/v1.71.0...v1.72.0) (2026-10-01)


### Features

* add gcs_metrics_uri for exporting tuning job metrics. ([a2adbb5](https://github.com/googleapis/go-genai/commit/a2adbb50f5a2b066e537c251adf12ba5dbf472c2))
* Add interactions ([b85860b](https://github.com/googleapis/go-genai/commit/b85860bb65baa88ef7fd1fd4528a5163d897b1f9))
* expose SpeechMetadata, VoiceConfig.voice, and SpeechAnnotation in public GenAI SDKs ([c342626](https://github.com/googleapis/go-genai/commit/c3426263052133c785bbadfeb554f037d21d9244))
* **genai:** refresh examples and add build tests for Go SDK examples ([a8402d6](https://github.com/googleapis/go-genai/commit/a8402d625c3b70470d81dca7d87f5d621e770135))
* implement environments files upload and download across .NET and Go SDKs ([ee76a1c](https://github.com/googleapis/go-genai/commit/ee76a1c35f21592c0dead523746c86638645258f))
* include labels for LiveClientSetup ([69b3fa3](https://github.com/googleapis/go-genai/commit/69b3fa3d5bcd2ace8fc2eb11d6127ca64bc51aa4))
* support continuation_token in GenerateContent ([3ecb7eb](https://github.com/googleapis/go-genai/commit/3ecb7ebbf750a30103da93f13d91daf0101343f3))
* support labels for Gemini API GenerateContent ([bf539c0](https://github.com/googleapis/go-genai/commit/bf539c082c392854344319f8955a236a5274913d))
* update discovery doc ([702e8d0](https://github.com/googleapis/go-genai/commit/702e8d0493918c44fc8a1d3081c87d4e8252fd8c))


### Bug Fixes

* **interactions:** ignore unchecked returns in mock server handlers in interaction_test.go ([1617851](https://github.com/googleapis/go-genai/commit/1617851cade14008c960736b2c88a5d79ab0cb9d))
* Update GitHub Actions lint workflow for Node 24 compatibility ([aeb441a](https://github.com/googleapis/go-genai/commit/aeb441ac8a8e24cf718162b9e03cbd77da140eaa))
* use `CreateAgentInteraction` for `Trigger.interaction` and `TriggerCreateParams.interaction` ([d918e85](https://github.com/googleapis/go-genai/commit/d918e85438735b4fda4b95eaf12b1c96554fe5cf))

## [1.71.0](https://github.com/googleapis/go-genai/compare/v1.70.0...v1.71.0) (2026-08-31)


### Features

* Add translation_config SDK support for GEAP. ([83c445d](https://github.com/googleapis/go-genai/commit/83c445da0b4b1a166e4fd10b97674afd53a84852))

## [1.70.0](https://github.com/googleapis/go-genai/compare/v1.69.0...v1.70.0) (2026-08-25)


### Features

* Add AudioTranscriptionConfigMode ([e601aac](https://github.com/googleapis/go-genai/commit/e601aac1f2565be602507ff4fc628018fa6ee045))

## [1.69.0](https://github.com/googleapis/go-genai/compare/v1.68.0...v1.69.0) (2026-08-19)


### Features

* Add `mode` enum (`VERBATIM`, `SMART`) to `AudioTranscriptionConfig` and `TranscriptionConfig`. ([5ca93e0](https://github.com/googleapis/go-genai/commit/5ca93e08f43c1065f44ac9b69df4ed7ccc548113))
* Add enable_data_retention to ToolParallelAiSearch, Add step_count to ReinforcementTuningHyperParameters, Add BidiGenerateContentSetup ([600a8cf](https://github.com/googleapis/go-genai/commit/600a8cfe12bf70aa40cf39dc0653d7a6603df1d9))
* Add IDLE state to live connection status enum and mark REQUIRES_ACTION as deprecated. ([2bbd248](https://github.com/googleapis/go-genai/commit/2bbd2486c8d318048b30c7a515aa9b98e8f76313))

## [1.68.0](https://github.com/googleapis/go-genai/compare/v1.67.0...v1.68.0) (2026-08-12)


### Features

* Add interaction_status to LiveServerContent ([b701130](https://github.com/googleapis/go-genai/commit/b701130e4472242891c3a1109d99bae5faf69d6d))

## [1.67.0](https://github.com/googleapis/go-genai/compare/v1.66.0...v1.67.0) (2026-08-06)


### Features

* Add TOO_MANY_TOOL_CALLS to FinishReason enum. ([e5a3783](https://github.com/googleapis/go-genai/commit/e5a37838b1cc6ae9f342cfdbe4ed8431df75bcb4))
* Support GoogleMaps Tool grounding_types places and routing ([d76fedf](https://github.com/googleapis/go-genai/commit/d76fedf5d327c331bcdcfaab36fda5073f28247a))
* Support HTTP retries in the Go GenAI SDK. ([45c6782](https://github.com/googleapis/go-genai/commit/45c6782d25105748bd750004df921f067e527c80))


### Bug Fixes

* Add propertyOrdering auto-population for ResponseSchema and ResponseJsonSchema for Dotnet SDK ([1e113a5](https://github.com/googleapis/go-genai/commit/1e113a5572ddacb0794cbd10dcec828ae21052ec))

## [1.66.0](https://github.com/googleapis/go-genai/compare/v1.65.0...v1.66.0) (2026-07-28)


### Features

* [GenerateContentConfig] Add GenerationConfig.audio_transcription_config and Part.audio_transcription. ([5d6dfc2](https://github.com/googleapis/go-genai/commit/5d6dfc276d582566522b43a30d13b65a15fb690c))
* Add flat `language_codes` field to `AudioTranscriptionConfig`. ([3169529](https://github.com/googleapis/go-genai/commit/31695296338b0b960b6374da101fca7398462867))
* Allow api key + proj/location for enterprise mode ([7357166](https://github.com/googleapis/go-genai/commit/7357166cc0623eefb548af9a11d4d85499d3a62a))

## [1.65.0](https://github.com/googleapis/go-genai/compare/v1.64.0...v1.65.0) (2026-07-21)


### Features

* A new field `custom_vocabulary` is added to message `.google.cloud.aiplatform.v1beta1.BidiGenerateContentSetup` ([7d5b833](https://github.com/googleapis/go-genai/commit/7d5b83362d9304343ea33eb0eac6462bcaeb589e))


### Bug Fixes

* add deprecation warnings to Imagen generate_images, edit_images, generate_videos (if using prompt/text/image args), LiveConnectConfig.GenerationConfig which will be removed in the next major version ([d77df44](https://github.com/googleapis/go-genai/commit/d77df44a722d1748666910bef14fa0c8852e12f7))
* Fix streaming truncation when HTTPOptions.Timeout is set. ([3417576](https://github.com/googleapis/go-genai/commit/3417576059b7e8c3ad058bcbc5ebf12611d1f4a9)), closes [#816](https://github.com/googleapis/go-genai/issues/816)

## [1.64.0](https://github.com/googleapis/go-genai/compare/v1.63.0...v1.64.0) (2026-07-15)


### Features

* Add history config. ([315c1b1](https://github.com/googleapis/go-genai/commit/315c1b1e439c31f7b84c0f026cafdeb6b0cc8e54))
* Populate per-modality prompt token count in embedding responses for gemini-embedding-2 ([7e186ba](https://github.com/googleapis/go-genai/commit/7e186ba131512a5bc87f27c7b3cf9882d66b55fd))

## [1.63.0](https://github.com/googleapis/go-genai/compare/v1.62.0...v1.63.0) (2026-07-15)


### Features

* Add history config. ([315c1b1](https://github.com/googleapis/go-genai/commit/315c1b1e439c31f7b84c0f026cafdeb6b0cc8e54))
* Add response_format and Translation_config in GenerationConfig ([caf2595](https://github.com/googleapis/go-genai/commit/caf25953db65011cd903d2b08631ea78e37c0a32))
* Add Tool.exa_ai_search for Gemini Enterprise API ([caf2595](https://github.com/googleapis/go-genai/commit/caf25953db65011cd903d2b08631ea78e37c0a32))
* Populate per-modality prompt token count in embedding responses for gemini-embedding-2 ([7e186ba](https://github.com/googleapis/go-genai/commit/7e186ba131512a5bc87f27c7b3cf9882d66b55fd))
* voice consent signature types across all SDK languages. ([ff4e260](https://github.com/googleapis/go-genai/commit/ff4e26052344e10a1364f9f5d45c52615c90ed26))


### Bug Fixes

* Fix exponential backoff bug in Go GenAI SDK. ([55b57b9](https://github.com/googleapis/go-genai/commit/55b57b95b75ffcc2413c76cea94c32002cc48e1d))

## [1.62.0](https://github.com/googleapis/go-genai/compare/v1.61.0...v1.62.0) (2026-06-24)


### Features

* Add ComputerUse.disabled_safety_policies ([c89e5eb](https://github.com/googleapis/go-genai/commit/c89e5eb0e45b11805adf87d419016e219b8ef5a9))

## [1.61.0](https://github.com/googleapis/go-genai/compare/v1.60.0...v1.61.0) (2026-06-17)


### Features

* Add audioOffset to VoiceActivity ([43a352f](https://github.com/googleapis/go-genai/commit/43a352fc5ceafff366259afececc0d816f0c3816))
* Add interimInputTranscription to LiveServerContent ([43a352f](https://github.com/googleapis/go-genai/commit/43a352fc5ceafff366259afececc0d816f0c3816))
* Add LanguageAuto, LanguageHints, and adaptationPhrases to AudioTranscriptionConfig ([43a352f](https://github.com/googleapis/go-genai/commit/43a352fc5ceafff366259afececc0d816f0c3816))

## [1.60.0](https://github.com/googleapis/go-genai/compare/v1.59.0...v1.60.0) (2026-06-04)


### Features

* Add ServiceTier to UsageMetadata ([74b1290](https://github.com/googleapis/go-genai/commit/74b1290a5c5cfef6ad8e8263ffc6aed8b4c4d865))

## [1.59.0](https://github.com/googleapis/go-genai/compare/v1.58.0...v1.59.0) (2026-06-03)


### Features

* Add Agent Platform MCP support to async generate_content ([4b138c2](https://github.com/googleapis/go-genai/commit/4b138c23dba7df1d76626fbc4565d4838469ce96))
* Add transcription language code. ([cc4dd9c](https://github.com/googleapis/go-genai/commit/cc4dd9cdd6e3c09044493c439c89cb67254539de))
* Add TranslationConfig for live translation. ([76f4126](https://github.com/googleapis/go-genai/commit/76f4126a18dbb6c4606f649e1f8400003364f785))
* additional computer_use field support for vertex. ([8831eb3](https://github.com/googleapis/go-genai/commit/8831eb39c99879b30695b3c1262d70a0b2b25450))
* Support 'additionalProperties', 'defs' and 'ref' in the GenerateContent.Schema type. ([996b831](https://github.com/googleapis/go-genai/commit/996b8316fdc4dfe1bb5d70e3af45542a4a55bf9e))
* Support Reinforcement Tuning in GenAI SDK ([fecb49e](https://github.com/googleapis/go-genai/commit/fecb49e3d7870921be23054457b7b5163b8bba4f))
* Support ReinforcementTuning in GenAI SDK including ValidateReward API method. ([c95d115](https://github.com/googleapis/go-genai/commit/c95d115482daa0e69a02b25c239bd232bf62f054))

## [1.58.0](https://github.com/googleapis/go-genai/compare/v1.57.0...v1.58.0) (2026-05-21)


### Features

* add `enable_prompt_injection_detection` for Computer Use feature for the Gemini API. ([19c2566](https://github.com/googleapis/go-genai/commit/19c2566dcfdbfdbc5821ab8ffb71f6155f084dab))
* add new fields ([1608e80](https://github.com/googleapis/go-genai/commit/1608e807c1aa9d80dfc484db6cc37f49ee4e69a1))

## [1.57.0](https://github.com/googleapis/go-genai/compare/v1.56.0...v1.57.0) (2026-05-12)


### Features

* Expose Test and Server of the Replay API Client for the cross module usage in the AgentPlatform module. ([27b142d](https://github.com/googleapis/go-genai/commit/27b142d7c2aea6794c4b9d88d6e3f68f69fb17a3))
* support Blocking FunctionCall in Live API in AgentPlatform (Vertex) ([e5e653c](https://github.com/googleapis/go-genai/commit/e5e653c939fb25dba1d54726dba6735b51002267))
* support speech to speech translation in Gemini Live ([621b55d](https://github.com/googleapis/go-genai/commit/621b55d07426e706991c7c9f2602658cf1068cbc))


### Bug Fixes

* Fix version redaction logic in the replay API client. ([af4c931](https://github.com/googleapis/go-genai/commit/af4c93111f6a266674370a45f3fb15e1742d064e))

## [1.56.0](https://github.com/googleapis/go-genai/compare/v1.55.0...v1.56.0) (2026-05-04)


### Features

* [Python] Multimodal file search ([c32ae6e](https://github.com/googleapis/go-genai/commit/c32ae6e6a1708942b96216f51750523091f2304b))
* Multimodal file search ([989d064](https://github.com/googleapis/go-genai/commit/989d0645da796e10c02ab2359512f600edc741d2))


### Bug Fixes

* Simplify generated Go URL path formatting when VertexAI and MLDev URLs are identical. ([d90a592](https://github.com/googleapis/go-genai/commit/d90a59223923bb95b58a79a6c080e953a966ae1d)), closes [#761](https://github.com/googleapis/go-genai/issues/761)

## [1.55.0](https://github.com/googleapis/go-genai/compare/v1.54.0...v1.55.0) (2026-04-29)


### Features

* Add `output_info` to `BatchJob` ([9ec7d3b](https://github.com/googleapis/go-genai/commit/9ec7d3bff89e75126652363def92a820179209e4))
* Add ImageResizeMode for GenerateVideos ([8fc27f4](https://github.com/googleapis/go-genai/commit/8fc27f4f670f864785424fcd8d0e7931c2989ecb))
* Add InternalApplyConverterToSliceWithRoot to the common utilities. ([7aaf1eb](https://github.com/googleapis/go-genai/commit/7aaf1eb1eab03698454be3f9398945d2365debeb))
* Add Vertex Dataset input and output options for batch jobs ([73ee07c](https://github.com/googleapis/go-genai/commit/73ee07cbdae9873271c90e66bb491178587f8495))
* introduce BackendEnterprise and GOOGLE_GENAI_USE_ENTERPRISE env var ([1181fe0](https://github.com/googleapis/go-genai/commit/1181fe03dfc10ebab1b7d760fce7b18ac22f86d1))

## [1.54.0](https://github.com/googleapis/go-genai/compare/v1.53.0...v1.54.0) (2026-04-13)


### Features

* Add "eu" as a supported service location for Vertex AI platform. ([9245aba](https://github.com/googleapis/go-genai/commit/9245aba251afea99b1560fae07b93498ed5b5d8e))
* Add Live Avatar new fields ([2ae252c](https://github.com/googleapis/go-genai/commit/2ae252caaf0d5273d5656d32858e54c354326248))
* Add webhook_config to batches.create() and models.generate_videos() ([4790027](https://github.com/googleapis/go-genai/commit/4790027b553d401d5cc99f21776dcfa49cbda16d))

## [1.53.0](https://github.com/googleapis/go-genai/compare/v1.52.1...v1.53.0) (2026-04-08)


### Miscellaneous Chores

* release 1.53.0 ([07f38c9](https://github.com/googleapis/go-genai/commit/07f38c926798eb5f4d9ef3af531ee3f4d91c6fd6))

## [1.52.1](https://github.com/googleapis/go-genai/compare/v1.52.0...v1.52.1) (2026-03-31)


### Bug Fixes

* Fix service_tier enums. ([5518442](https://github.com/googleapis/go-genai/commit/5518442a2a8dac4a00ad4248470ec995604974f6))

## [1.52.0](https://github.com/googleapis/go-genai/compare/v1.51.0...v1.52.0) (2026-03-27)


### Features

* Add labels field to Veo configs ([3fab63a](https://github.com/googleapis/go-genai/commit/3fab63a5f628b8ffe35fe75c325108a75e5c5add))
* Add model_status to GenerateContentResponse (Gemini API only) ([8c040e3](https://github.com/googleapis/go-genai/commit/8c040e35aaab4089303fbd0fcacdf80ae85cc9df))
* Add part_metadata in Part (Gemini API only) ([8c040e3](https://github.com/googleapis/go-genai/commit/8c040e35aaab4089303fbd0fcacdf80ae85cc9df))
* Add service tier to GenerateContent. ([c07b6a0](https://github.com/googleapis/go-genai/commit/c07b6a0b47408e038264a4b0d85183e4240cb30a))
* **genai:** add TURN_INCLUDES_AUDIO_ACTIVITY_AND_ALL_VIDEO to TurnCoverage ([ea49f9a](https://github.com/googleapis/go-genai/commit/ea49f9a7d885d7d0fb2016c7621b1d22eee06b26))
* support hyperparameters in distillation tuning ([b8873ea](https://github.com/googleapis/go-genai/commit/b8873ea18126d825b841794414c05c66cb2bc094))
* Support rendered_parts in GroundingSupport ([8c040e3](https://github.com/googleapis/go-genai/commit/8c040e35aaab4089303fbd0fcacdf80ae85cc9df))


### Bug Fixes

* Fix empty InlinedEmbedContentResponses for inline batch embeddings in Go GenAI SDK ([e70c9d1](https://github.com/googleapis/go-genai/commit/e70c9d111e5f70e684537ae3ebb3fcaaf839d642)), closes [#712](https://github.com/googleapis/go-genai/issues/712)
* support us region routing ([09d5be3](https://github.com/googleapis/go-genai/commit/09d5be32d28541debeb2fbfae13be29e51d0b42d))

## [1.51.0](https://github.com/googleapis/go-genai/compare/v1.50.0...v1.51.0) (2026-03-17)


### Features

* Support include_server_side_tool_invocations for genai. ([cec4bfd](https://github.com/googleapis/go-genai/commit/cec4bfd51223b19740526a44a610a8c06de737d4))

## [1.50.0](https://github.com/googleapis/go-genai/compare/v1.49.0...v1.50.0) (2026-03-12)


### Features

* Add inference_generation_config to EvaluationConfig for Tuning ([21b360f](https://github.com/googleapis/go-genai/commit/21b360fd8db6e14185262b5ed2b693c609fd10a0))
* Add register_files ([43a12bf](https://github.com/googleapis/go-genai/commit/43a12bf26fa5a3ea30f5da6e5cf0c3b84bb47aa2))
* Allow custom endpoints for authentication with Vertex AI in Go ([0ebf016](https://github.com/googleapis/go-genai/commit/0ebf016d9458ce9d93b68bc4ec6ba0e549dc7d79))
* enable language code for audio transcription config in Live API for Vertex AI ([59610d4](https://github.com/googleapis/go-genai/commit/59610d4dfb093df13ac8de1cdbad925edb623a89))

## [1.49.0](https://github.com/googleapis/go-genai/compare/v1.48.0...v1.49.0) (2026-02-28)


### Features

* Update data types from discovery doc. ([37134ea](https://github.com/googleapis/go-genai/commit/37134ea8c0c17d262c26ed46e31ada75406dff02))

## [1.48.0](https://github.com/googleapis/go-genai/compare/v1.47.0...v1.48.0) (2026-02-25)


### Features

* Add Image Grounding support to GoogleSearch tool ([ba34adf](https://github.com/googleapis/go-genai/commit/ba34adf470dbb213383df5951ee641cd899958ef))
* enable server side MCP and disable all other AFC when server side MCP is configured. ([a550b3c](https://github.com/googleapis/go-genai/commit/a550b3c7f84e0fe2fd5e5221ac3aa7d20ce4cbf2))

## [1.47.0](https://github.com/googleapis/go-genai/compare/v1.46.0...v1.47.0) (2026-02-18)


### Features

* Support multimodal embedding for Gemini Embedding 2.0 and support MaaS models in Models.embed_content() (Vertex AI API) ([ef61dd1](https://github.com/googleapis/go-genai/commit/ef61dd1f3c65e185c594d07a2cf928e14f3b04ec))

## [1.46.0](https://github.com/googleapis/go-genai/compare/v1.45.0...v1.46.0) (2026-02-09)


### Features

* Support encryption_spec in tuning job creation configuration for GenAI SDK ([025a3f0](https://github.com/googleapis/go-genai/commit/025a3f0c8d88c95ebb35f884e35d389cfdd7affa))


### Bug Fixes

* round up timeout ([4150d97](https://github.com/googleapis/go-genai/commit/4150d9759ab3cd35a8bea3040991c1e906f8e787))

## [1.45.0](https://github.com/googleapis/go-genai/compare/v1.44.0...v1.45.0) (2026-02-04)


### Features

* Update data types from discovery doc. ([10f6ed9](https://github.com/googleapis/go-genai/commit/10f6ed99013387f1435f9d0fbdd89bc15581485f))

## [1.44.0](https://github.com/googleapis/go-genai/compare/v1.43.0...v1.44.0) (2026-01-30)


### Features

* Support distillation tuning ([cf4c39c](https://github.com/googleapis/go-genai/commit/cf4c39c1a88af7c00ebe92a4a04a9def3de7939d))
* Support OSS Tuning in GenAI SDK ([9621775](https://github.com/googleapis/go-genai/commit/962177563194d9ff8021bec3afff45e4b9ec7ebc))


### Bug Fixes

* Add metadata in batch inlined response ([f8e6b9b](https://github.com/googleapis/go-genai/commit/f8e6b9b9fa6251f798ae581448bd291dfe5398ec))

## [1.43.0](https://github.com/googleapis/go-genai/compare/v1.42.0...v1.43.0) (2026-01-18)


### Features

* Add ModelArmorConfig support for prompt and response sanitization via the Model Armor service ([580063f](https://github.com/googleapis/go-genai/commit/580063fe5dce4998d0069aec02f6c6d0c01b6016))
* Update data types from discovery doc. ([6842c63](https://github.com/googleapis/go-genai/commit/6842c631b5502558ffec2b8faa6474b74f5374d0))
* Update data types from discovery doc. ([8065f85](https://github.com/googleapis/go-genai/commit/8065f85e4e6f2c5210a20e4202032cc8a557babc))

## [1.42.0](https://github.com/googleapis/go-genai/compare/v1.41.1...v1.42.0) (2026-01-15)


### Features

* voice activity support ([b7bfe9b](https://github.com/googleapis/go-genai/commit/b7bfe9b2253f1a948c9128ff73ef45af7819ba9d))

## [1.41.1](https://github.com/googleapis/go-genai/compare/v1.41.0...v1.41.1) (2026-01-14)


### Bug Fixes

* Correct json tag typo in EntityLabel ([096bff8](https://github.com/googleapis/go-genai/commit/096bff81a61d2d273b2e6a205a614000a06fc26d))

## [1.41.0](https://github.com/googleapis/go-genai/compare/v1.40.0...v1.41.0) (2026-01-07)


### Features

* [Python] add RegisterFiles so gcs files can be used with genai. ([3062834](https://github.com/googleapis/go-genai/commit/3062834b6504280e64de51f82a396d51043292f6))
* Add gemini-3-pro-preview support for local tokenizer ([1eeac81](https://github.com/googleapis/go-genai/commit/1eeac81c22c509d77a632e52c7cd1b9eec5eec10))
* Add PersonGeneration to ImageConfig for Vertex Gempix ([062e7e1](https://github.com/googleapis/go-genai/commit/062e7e151b9816aeebc36c630ec12438a3eb9cfd))

## [1.40.0](https://github.com/googleapis/go-genai/compare/v1.39.0...v1.40.0) (2025-12-16)


### Features

* Add minimal and medium thinking levels. ([a7c0ed8](https://github.com/googleapis/go-genai/commit/a7c0ed8b1fcade06ffcc62a91344e36e56d17f37))
* Add ultra high resolution to the media resolution in Parts. ([47b89eb](https://github.com/googleapis/go-genai/commit/47b89ebb0cb9531bd440afb15df14a9668142f72))
* ephemeral token support in go ([7515bbe](https://github.com/googleapis/go-genai/commit/7515bbef37d86ac0d695c11d81c31a42cb330e7e))
* support multi speaker for Vertex AI ([457541d](https://github.com/googleapis/go-genai/commit/457541d1839e37fe7bd588462ecb42b670a1ec1c))

## [1.39.0](https://github.com/googleapis/go-genai/compare/v1.38.0...v1.39.0) (2025-12-10)


### Features

* Add enableEnhancedCivicAnswers feature in GenerateContentConfig ([dd25df7](https://github.com/googleapis/go-genai/commit/dd25df730c6060e39ab3ba9d7749d8fc75d6c8b7))
* Add IMAGE_RECITATION and IMAGE_OTHER enum values to FinishReason ([33aa4f2](https://github.com/googleapis/go-genai/commit/33aa4f28afcea135e8f8947341ff334afc85fe70))
* Add voice activity detection signal. ([326059c](https://github.com/googleapis/go-genai/commit/326059c108bdc628bf35d75837b1bb23b1b1fa99))

## [1.38.0](https://github.com/googleapis/go-genai/compare/v1.37.0...v1.38.0) (2025-12-08)


### Features

* Support ReplicatedVoiceConfig ([fd19393](https://github.com/googleapis/go-genai/commit/fd1939328de25eda7452630c06ef57f2bcc0d5f9))

## [1.37.0](https://github.com/googleapis/go-genai/compare/v1.36.0...v1.37.0) (2025-12-02)


### Features

* Add empty response for tunings.cancel() ([ace417d](https://github.com/googleapis/go-genai/commit/ace417dc92ed4a84979160cc8eacf2e0ed72f98e))

## [1.36.0](https://github.com/googleapis/go-genai/compare/v1.35.0...v1.36.0) (2025-11-17)


### Features

* add display name to FunctionResponseBlob ([66bd0fb](https://github.com/googleapis/go-genai/commit/66bd0fbf3504ac9f8b01d173a14110af0fabe41d))
* add display name to FunctionResponseFileData ([f470cff](https://github.com/googleapis/go-genai/commit/f470cff5a212cbc0fbda00177b2bfb69c56eb6b1))
* Add generate_content_config.thinking_level ([93b2586](https://github.com/googleapis/go-genai/commit/93b2586dfb392b5f51f36cbbc9d2ac96458c2959))
* Add image output options to ImageConfig for Vertex ([c4b28c3](https://github.com/googleapis/go-genai/commit/c4b28c34141198d96941cad4837edce76bbe764c))
* Add part.media_resolution ([93b2586](https://github.com/googleapis/go-genai/commit/93b2586dfb392b5f51f36cbbc9d2ac96458c2959))
* support Function call argument streaming for all languages ([dd5ec01](https://github.com/googleapis/go-genai/commit/dd5ec01f2186ad777be914f0b33a9e87a2e947d4))

## [1.35.0](https://github.com/googleapis/go-genai/compare/v1.34.0...v1.35.0) (2025-11-12)


### Features

* Add `ToGenerationConfig` method to `GenerateContentConfig`. fixes [#506](https://github.com/googleapis/go-genai/issues/506) ([bd53df4](https://github.com/googleapis/go-genai/commit/bd53df47bb10e8d52dbf5cc200b9c33222947eb5))


### Bug Fixes

* Add missing fields to the model types ([9e1b329](https://github.com/googleapis/go-genai/commit/9e1b3290976f0bf0e640c49a50a8f864c93e7da4))
* Fix base_steps parameter for recontext_image ([4f90d03](https://github.com/googleapis/go-genai/commit/4f90d03d5790fae86f3ea18601f7ce98aba99568))
* Fix models.list() filter parameter ([f5859fd](https://github.com/googleapis/go-genai/commit/f5859fd6b36a6b5c9a6deb28434591ee58b60230))

## [1.34.0](https://github.com/googleapis/go-genai/compare/v1.33.0...v1.34.0) (2025-11-05)


### Features

* Add `UseDefaultCredentials` method to `ClientConfig`. ([d15baab](https://github.com/googleapis/go-genai/commit/d15baab4f79e01d396fa4e8f707cdcd19f6ce404))
* add complete stats to BatchJob ([0df87d7](https://github.com/googleapis/go-genai/commit/0df87d71edaa743f42665e403dd834af81fa6d33))
* Add FileSearch tool and associated FileSearchStore management APIs ([8ce95c8](https://github.com/googleapis/go-genai/commit/8ce95c8eb5fc5b49a74b604729cc967596184850))
* Add FileSearch tool and associated FileSearchStore management APIs ([3e0a744](https://github.com/googleapis/go-genai/commit/3e0a74410171fc42b6d94e9ca18ca2c8a2b8d6c4))
* Add image_size to ImageConfig (Early Access Program) ([027f29c](https://github.com/googleapis/go-genai/commit/027f29ce42fc22bf4861a10a5b5f35ad6ebb77e4))
* Added phish filtering feature. ([eb849d1](https://github.com/googleapis/go-genai/commit/eb849d1e13be374f6751fe7374ab0a58a547781c))


### Bug Fixes

* prevent nil pointer dereference panic in newAPIError function ([251f7bf](https://github.com/googleapis/go-genai/commit/251f7bf00c59b4cbbf74ad35232dce998341df75))
* prevent nil pointer dereference panic in newAPIError function ([#468](https://github.com/googleapis/go-genai/issues/468)) ([ba15429](https://github.com/googleapis/go-genai/commit/ba15429569bdb82ecb78618afa8be2f05ed6c4e2))

## [1.33.0](https://github.com/googleapis/go-genai/compare/v1.32.0...v1.33.0) (2025-10-29)


### Features

* Add safety_filter_level and person_generation for Imagen upscaling ([3d7b57a](https://github.com/googleapis/go-genai/commit/3d7b57a389322c52e2bd8901a6fae0dbdd2c3720))
* Add support for preference optimization tuning in the SDK. ([a6db7fe](https://github.com/googleapis/go-genai/commit/a6db7fe8233501c8457ec7fb8d6b3a132bfb7944))
* Pass file name to the backend when uploading with a file path ([6b5e4f4](https://github.com/googleapis/go-genai/commit/6b5e4f4939a8b13da27fab65731a3423191e2790))
* support default global location when not using api key with vertexai backend ([44f01d6](https://github.com/googleapis/go-genai/commit/44f01d636bff7310bdcfcc5200118fe6ea4a5e2b))

## [1.32.0](https://github.com/googleapis/go-genai/compare/v1.31.0...v1.32.0) (2025-10-21)


### Features

* Add enable_enhanced_civic_answers in GenerationConfig ([c876512](https://github.com/googleapis/go-genai/commit/c87651298d18a77e27f8daba2db0e19074408781))
* support jailbreak in HarmCategory and BlockedReason ([65e1efc](https://github.com/googleapis/go-genai/commit/65e1efc38ca1e5f958be90eac83668b357187187))


### Bug Fixes

* change back SingleEmbedContentResponse.TokenCount to int64 due to mistake in [#557](https://github.com/googleapis/go-genai/issues/557) ([e05f15d](https://github.com/googleapis/go-genai/commit/e05f15d3df064f9ec0e79ab3b6b08fea540e7803))
* do not append project and client for Vertex AI when using API key ([c27f13a](https://github.com/googleapis/go-genai/commit/c27f13a44e51f770bc363b6c8922f0a1cb29ae42)), closes [#564](https://github.com/googleapis/go-genai/issues/564)

## [1.31.0](https://github.com/googleapis/go-genai/compare/v1.30.0...v1.31.0) (2025-10-15)


### Features

* support CreateEmebddings in batches.go ([a488476](https://github.com/googleapis/go-genai/commit/a48847605327c60c49b8276d197bb1dca443730e))
* Support video extension for Veo on Gemini Developer API ([14ecba9](https://github.com/googleapis/go-genai/commit/14ecba9e08e02eed6c72d8bed3b381eb8f31d0fd))

## [1.30.0](https://github.com/googleapis/go-genai/compare/v1.29.0...v1.30.0) (2025-10-10)


### Features

* Enable Google Maps tool for Genai. ([9aba5c7](https://github.com/googleapis/go-genai/commit/9aba5c7ee99884d0ae5a8b3d94f1abc128523a37))
* Support enableWidget feature in GoogleMaps ([cd1e6b7](https://github.com/googleapis/go-genai/commit/cd1e6b7b1b3d79b28a580f787abc5f296522f313))
* Support Gemini batch inline request's metadata and add test coverage to safety setting ([f12f353](https://github.com/googleapis/go-genai/commit/f12f3530050f06d34fa280b8827f9c7514f3c98f))

## [1.29.0](https://github.com/googleapis/go-genai/compare/v1.28.0...v1.29.0) (2025-10-08)


### Features

* Add labels field to Imagen configs ([d01fe5e](https://github.com/googleapis/go-genai/commit/d01fe5e157f9c27a61464ed99c816b73d64d6dbb))
* Add utility methods for creating `FunctionResponsePart` and creating FunctionResponse `Part` with `FunctionResponseParts` ([10de2ab](https://github.com/googleapis/go-genai/commit/10de2ab112ae5d3c67f0591a5c58412f40206372))
* Enable Ingredients to Video and Advanced Controls for Veo on Gemini Developer API (Early Access Program) ([3165554](https://github.com/googleapis/go-genai/commit/31655546a8254f2c0571da7a9d15d00b6111ad6a))

## [1.28.0](https://github.com/googleapis/go-genai/compare/v1.27.0...v1.28.0) (2025-10-02)


### Features

* Add `NO_IMAGE` enum value to `FinishReason` ([4f65f45](https://github.com/googleapis/go-genai/commit/4f65f457b41b112312dc3fa771ee61ef4692b402))
* Add thinking_config for live ([54152b2](https://github.com/googleapis/go-genai/commit/54152b2e6509b1a6fea20df829e366e388bfe6fc))

## [1.27.0](https://github.com/googleapis/go-genai/compare/v1.26.0...v1.27.0) (2025-10-01)


### Features

* Add `ImageConfig` to `GenerateContentConfig` ([55399fd](https://github.com/googleapis/go-genai/commit/55399fdab38bdf88857ed1a4bc50822780f42520))
* rename ComputerUse tool (early access) ([d976966](https://github.com/googleapis/go-genai/commit/d9769665237fb266eb0063af26124e7d76557ca4))


### Bug Fixes

* fix system_instruction mapping issue in batches module ([c862a6d](https://github.com/googleapis/go-genai/commit/c862a6de5307a363478bee210d73c6f1e3199d8b))

## [1.26.0](https://github.com/googleapis/go-genai/compare/v1.25.0...v1.26.0) (2025-09-25)


### Features

* Add FunctionResponsePart & ToolComputerUse.excludedPredefinedFunctions ([8b97cef](https://github.com/googleapis/go-genai/commit/8b97cefe4683fdba3be021d8c7025b46c5327a42))
* Support Imagen 4 Ingredients on Vertex ([a9ab364](https://github.com/googleapis/go-genai/commit/a9ab364b51b120b119abf62f6bb6aecc32684775))


### Bug Fixes

* Expose `JOB_STATE_RUNNING` and `JOB_STATE_EXPIRED` for Gemini Batches states ([26e0182](https://github.com/googleapis/go-genai/commit/26e01826137144aaaa0035600eb28c6b194283ab))
* fix systemInstruction mapping issue in batch generate content. fixes [#505](https://github.com/googleapis/go-genai/issues/505) ([3997ea2](https://github.com/googleapis/go-genai/commit/3997ea21bb6447848980037eb3d269f4bf7eacda))
* initialization of `pre_tuned_model_checkpoint_id` from tuning config. ([b093bcf](https://github.com/googleapis/go-genai/commit/b093bcf876c8e84fe5675373e4485554aa3015a7))
* Prevent adding `,string` JSON tag for `int64`/`uint64` fields in `Schema` class. fixes [#511](https://github.com/googleapis/go-genai/issues/511) [#481](https://github.com/googleapis/go-genai/issues/481) ([3423dd3](https://github.com/googleapis/go-genai/commit/3423dd359db32d55c7e91008f7a5475cc1eb790c))

## [1.25.0](https://github.com/googleapis/go-genai/compare/v1.24.0...v1.25.0) (2025-09-16)


### Features

* Add 'turn_complete_reason' and 'waiting_for_input' fields. ([2d48288](https://github.com/googleapis/go-genai/commit/2d48288d405b16474011e018cbb10096c5957c93))
* Add `VideoGenerationMaskMode` enum for Veo 2 Editing ([65f9058](https://github.com/googleapis/go-genai/commit/65f9058b728748bfe8b83d0178300249c3700d10))
* local tokenizer for text ([ee46a52](https://github.com/googleapis/go-genai/commit/ee46a52de5e0e8678f0be3269de4cf6a60c90696))

## [1.24.0](https://github.com/googleapis/go-genai/compare/v1.23.0...v1.24.0) (2025-09-09)


### Features

* [Python] Implement async embedding batches for MLDev. ([f32fb26](https://github.com/googleapis/go-genai/commit/f32fb26a125e0df212c1a27615de4899f4ba791a))
* Add labels to create tuning job config ([c13a2a5](https://github.com/googleapis/go-genai/commit/c13a2a5f68d867122d2d7e3a7f2b58784c9df20f))
* generate the function_call class's converters ([995a3ac](https://github.com/googleapis/go-genai/commit/995a3acc0a7bd9bdf3048fb332f23c21a36a2b62))
* Support Veo 2 Editing on Vertex ([7fd6940](https://github.com/googleapis/go-genai/commit/7fd694074b5488b0eb2d5d0cf2f4e0d75de16533))


### Bug Fixes

* Enable `id` field in `FunctionCall` for Vertex AI. ([a3f3c2b](https://github.com/googleapis/go-genai/commit/a3f3c2b37ef065b43cb4ab27f7b60c0c89a8684c))

## [1.23.0](https://github.com/googleapis/go-genai/compare/v1.22.0...v1.23.0) (2025-09-02)


### Features

* Add resolution field for Gemini Developer API Veo 3 generation ([b6a989c](https://github.com/googleapis/go-genai/commit/b6a989cdcad0a3f006a1753f6bac5e91df2914ba))

## [1.22.0](https://github.com/googleapis/go-genai/compare/v1.21.0...v1.22.0) (2025-08-27)


### Features

* add `sdkHttpResponse.headers` to *Delete responses. ([ac0e763](https://github.com/googleapis/go-genai/commit/ac0e7632e5760378d0751cc8c9224bbd6a1bad0c))
* Add add_watermark field for recontext_image (Virtual Try-On, Product Recontext) ([07b6f57](https://github.com/googleapis/go-genai/commit/07b6f573b2941fd22e5d68df09610f0d910b3463))
* Add output_gcs_uri to Imagen upscale_image ([c08d9f3](https://github.com/googleapis/go-genai/commit/c08d9f35c3dce6da9854842926aeec61593ff02a))
* Add VALIDATED mode into FunctionCallingConfigMode ([c282e79](https://github.com/googleapis/go-genai/commit/c282e79bed1ac0fd60facbffe3dde74b8d240a01))
* Add VideoGenerationReferenceType enum for generate_videos ([635b825](https://github.com/googleapis/go-genai/commit/635b825bedd2bbe5d2e84eca78e0d3b08eecdc31))
* refactor Go SDK to use pointers for optional parameters ([3ff328a](https://github.com/googleapis/go-genai/commit/3ff328ac19ce7b4429ce6d75f2fe2d1ffaf37a37))
* support tunings.cancel in the genai SDK for Python, Java, JS, and Go ([8c46fd2](https://github.com/googleapis/go-genai/commit/8c46fd26e1985f15d510ed0f4d4cefcdd2110af7))

## [1.21.0](https://github.com/googleapis/go-genai/compare/v1.20.0...v1.21.0) (2025-08-18)


### Features

* Support Imagen image segmentation on Vertex ([2a38843](https://github.com/googleapis/go-genai/commit/2a388434bc2bd9d564479e1d8db6eb4ffdadcb68))
* Support Veo 2 Reference Images to Video Generation on Vertex ([9894324](https://github.com/googleapis/go-genai/commit/9894324c30a4a73614f1c4ed9ce9ebf67eb7a5a9))


### Bug Fixes

* Add a missing resp.Body.Close() to deserializeStreamResponse. ([bf3fb3f](https://github.com/googleapis/go-genai/commit/bf3fb3f37172fbff4d4045ebe781d8f03f7fb23a))

## [1.20.0](https://github.com/googleapis/go-genai/compare/v1.19.0...v1.20.0) (2025-08-13)


### Features

* enable continuous fine-tuning on a pre-tuned model in the SDK. ([1f20493](https://github.com/googleapis/go-genai/commit/1f204939b8d68d8f5c9d739ade69716a03be28f1))
* support document name in grounding metadata ([f673e20](https://github.com/googleapis/go-genai/commit/f673e200ce5663de3f62b832a4bafc756494da75))
* Support exclude_domains in Google Search and Enterprise Web Search ([2547ad1](https://github.com/googleapis/go-genai/commit/2547ad1a4f07ac1111b14a6352a64bc4d7bea5a5))

## [1.19.0](https://github.com/googleapis/go-genai/compare/v1.18.0...v1.19.0) (2025-08-06)


### Features

* Add image_size field for Gemini Developer API Imagen 4 generation ([3ccd2b0](https://github.com/googleapis/go-genai/commit/3ccd2b086ecc761dd0492bae030f9ce7501e17c1))
* Add parts length check ([#444](https://github.com/googleapis/go-genai/issues/444)) ([a4896f3](https://github.com/googleapis/go-genai/commit/a4896f37c756e9cf9b69a9ed38db00bf36e28f0d))
* allow methods in batch to return headers in sdk_http_response by default ([3a1d6d8](https://github.com/googleapis/go-genai/commit/3a1d6d83a10b53fc44c7cc06e1d3b0426a437c98))
* enable responseId for Gemini Developer API ([9845a91](https://github.com/googleapis/go-genai/commit/9845a919d768d7ced4857518b3155426105c5d85))
* support curated history in the Go chats module. ([2b99b83](https://github.com/googleapis/go-genai/commit/2b99b83451ed6e622e985baf68461c3ad03e793e))
* Support image recontext on Vertex ([fc7ee78](https://github.com/googleapis/go-genai/commit/fc7ee78fcae0f196deeaf8ccac4592905112c60c))
* Support new enum types for UrlRetrievalStatus ([ef63a73](https://github.com/googleapis/go-genai/commit/ef63a73505062e763df5f33559c6b0ba160e22ca))

## [1.18.0](https://github.com/googleapis/go-genai/compare/v1.17.0...v1.18.0) (2025-07-30)


### Features

* support response headers in Go for all methods. ([4865b93](https://github.com/googleapis/go-genai/commit/4865b9366e72f1ee5f124346bd15198d3582e7f1))

## [1.17.0](https://github.com/googleapis/go-genai/compare/v1.16.0...v1.17.0) (2025-07-17)


### Features

* Add generateVideosFromSource in Go, refactor private generateVideos ([cd625ec](https://github.com/googleapis/go-genai/commit/cd625ec384e059ae5c09587421ad089a76d9ab8b))
* Add image_size field for Vertex Imagen 4 generation ([5458a1c](https://github.com/googleapis/go-genai/commit/5458a1c3a422c1575328c7bb8aed9f8241dcac34))
* Support HTTPOptions.ExtraBody ([bce0d4a](https://github.com/googleapis/go-genai/commit/bce0d4a53e78a61c8598d9004a9f228c204e58e4))

## [1.16.0](https://github.com/googleapis/go-genai/compare/v1.15.0...v1.16.0) (2025-07-16)


### Features

* Add `addWatermark` parameter to the edit image configuration. ([d7e2847](https://github.com/googleapis/go-genai/commit/d7e284753de40e21ea6df0a5e821f9973d8aa3e3))
* add Tuning support for Go ([0c90d6c](https://github.com/googleapis/go-genai/commit/0c90d6c7471f9634ef539a98a6dc1f15cf67446b))
* Migrate Go file.create method to use the sdk_http_response field and remove http_headers ([082b7c7](https://github.com/googleapis/go-genai/commit/082b7c7ad7a9f447e0ea07e8cb8f949fef578572))


### Bug Fixes

* **live:** Enhance security by moving api key from query parameters to header ([7cc7b7c](https://github.com/googleapis/go-genai/commit/7cc7b7c722d554796bec9f8bbd1af374be0b4892))

## [1.15.0](https://github.com/googleapis/go-genai/compare/v1.14.0...v1.15.0) (2025-07-09)


### Features

* Add new languages for Imagen 4 prompt language ([afeabc2](https://github.com/googleapis/go-genai/commit/afeabc2afbac49b25eb7cd157192445da5f545d3))
* make credentials optional when providing HTTPClient ([8b63004](https://github.com/googleapis/go-genai/commit/8b630040d5ca97f6bcf627f28a0628a944ae8432))

## [1.14.0](https://github.com/googleapis/go-genai/compare/v1.13.0...v1.14.0) (2025-07-01)


### Features

* Enable HttpOptions timeout ([1ca3aaf](https://github.com/googleapis/go-genai/commit/1ca3aaf8f4cfa786226eba1dbfb361dda574f2f7))
* Support Batches delete ([b2cf7bb](https://github.com/googleapis/go-genai/commit/b2cf7bb6b1f091fb18e4a8bb40e07480e7d448a4))
* Support different media input in Vertex Live API ([b6650b5](https://github.com/googleapis/go-genai/commit/b6650b51d88028cab0eb674028aef130185ae560))

## [1.13.0](https://github.com/googleapis/go-genai/compare/v1.12.0...v1.13.0) (2025-06-25)


### Features

* Add compressionQuality enum for generate_videos ([061e567](https://github.com/googleapis/go-genai/commit/061e5674e1744d3bdaade62d3fb8f94c65e77c4c))
* Add enhance_input_image and image_preservation_factor fields for upscale_image ([6b9e07f](https://github.com/googleapis/go-genai/commit/6b9e07fee4864b54690e84ee9b67cf8a588d89d9))
* Batches support in Go ([dcae33f](https://github.com/googleapis/go-genai/commit/dcae33f83abfbad8b3cd14930ca0514a61a217d8))
* expose the responseJsonSchema in GenerateContentConfig ([611adde](https://github.com/googleapis/go-genai/commit/611adde2f1989e66b6e5d029f7d077e7630ada71))

## [1.12.0](https://github.com/googleapis/go-genai/compare/v1.11.1...v1.12.0) (2025-06-18)


### Features

* enable json schema for controlled output and function declaration. ([f2abe6b](https://github.com/googleapis/go-genai/commit/f2abe6b739b57ef46b1f7b459b9ce1fed3a6956c))

## [1.11.1](https://github.com/googleapis/go-genai/compare/v1.11.0...v1.11.1) (2025-06-13)


### Bug Fixes

* Exclude video field from GenerateVideos to restore backwards compatibility in Go SDK ([a868b8b](https://github.com/googleapis/go-genai/commit/a868b8b1f989a486ff183e48ecc76891def14c41))
* Fix precedence when reading from environment variables api key and project for Go SDK ([46bf8cc](https://github.com/googleapis/go-genai/commit/46bf8ccc2b0f88ee50f352ef04bb8ae73f0feb43))

## [1.11.0](https://github.com/googleapis/go-genai/compare/v1.10.0...v1.11.0) (2025-06-11)


### Features

* Add datastore_spec field for VertexAISearch ([489ee80](https://github.com/googleapis/go-genai/commit/489ee809e71b5dbbf49757e2d68c29f0295445a1))
* Add support for Veo frame interpolation and video extension ([eae965b](https://github.com/googleapis/go-genai/commit/eae965bbdb60befee32b7496ca01aa172890cb9b))
* RAG - Introducing context storing for Gemini Live API. ([b752aa0](https://github.com/googleapis/go-genai/commit/b752aa0656bb72ccf9d2eeb4d12585d0ec04743e))
* Support API keys for VertexAI mode for Go SDK ([3b4aadf](https://github.com/googleapis/go-genai/commit/3b4aadf46f3ac4b075bec608657e81f2c8163069))


### Bug Fixes

* handle structured error in the stream chunk. fixes [#355](https://github.com/googleapis/go-genai/issues/355) ([fb361ac](https://github.com/googleapis/go-genai/commit/fb361acd2705a19a113aa192aee9205d3542cdd3))

## [1.10.0](https://github.com/googleapis/go-genai/compare/v1.9.0...v1.10.0) (2025-06-05)


### Features

* add extras request provider to the HTTP options ([7a00367](https://github.com/googleapis/go-genai/commit/7a00367377e00d41a6b599fbd0a9cc08ba03ab81))


### Bug Fixes

* Merge ExtrasRequestProvider for client level config and function level config ([f63de00](https://github.com/googleapis/go-genai/commit/f63de00a51227fb5aec4bd72a738ae60b94d499e))

## [1.9.0](https://github.com/googleapis/go-genai/compare/v1.8.0...v1.9.0) (2025-06-04)


### Features

* Add enhance_prompt field for Gemini Developer API generate_videos ([04c9207](https://github.com/googleapis/go-genai/commit/04c92074d3c12b4cd2b00834086eb33c57c11a31))
* Enable url_context for Vertex ([6ca5b9c](https://github.com/googleapis/go-genai/commit/6ca5b9c20f41d54e5ef0856f008cd15b065ca5d0))
* **go:** Support `GEMINI_API_KEY` as environment variable for setting API key. ([83ba1e0](https://github.com/googleapis/go-genai/commit/83ba1e01082521c6160f8f7f87eefe32e66a6c2b))

## [1.8.0](https://github.com/googleapis/go-genai/compare/v1.7.0...v1.8.0) (2025-05-30)


### Features

* Adding `thought_signature` field to the `Part` to store the signature for thoughts. ([080fd90](https://github.com/googleapis/go-genai/commit/080fd90ce79acdf77cb74f803f721e643e711740))
* include UNEXPECTED_TOOL_CALL enum value to FinishReason for Vertex AI APIs. ([03f0ea1](https://github.com/googleapis/go-genai/commit/03f0ea1c1bd94b8848c0e4abfa1c63a765ba7673))


### Bug Fixes

* Rename LiveEphemeralParameters to LiveConnectConstraints. ([e7c5ee7](https://github.com/googleapis/go-genai/commit/e7c5ee71b6d028ded68826c0b3358372a8d38f13))

## [1.7.0](https://github.com/googleapis/go-genai/compare/v1.6.0...v1.7.0) (2025-05-28)


### Features

* Add generate_audio field for private testing of video generation ([d48d6f3](https://github.com/googleapis/go-genai/commit/d48d6f354e8d914c65f65244d87046d59167db3b))
* support new fields in FileData, GenerationConfig, GroundingChunkRetrievedContext, RetrievalConfig, Schema, TuningJob, VertexAISearch, ([9331c82](https://github.com/googleapis/go-genai/commit/9331c8285a9be325226ab32307db2e3fdb007652))


### Bug Fixes

* use correct mimetype for image content ([#301](https://github.com/googleapis/go-genai/issues/301)) ([ddc69b8](https://github.com/googleapis/go-genai/commit/ddc69b8a3d6eca1130964dcf838764b8c8de41d7))

## [1.6.0](https://github.com/googleapis/go-genai/compare/v1.5.0...v1.6.0) (2025-05-19)


### Features

* add `time range filter` to Google Search Tool ([02bec9d](https://github.com/googleapis/go-genai/commit/02bec9d69fe6d28848c09f23897c4b5149825250))
* Add basic support for async function calling. ([514cf37](https://github.com/googleapis/go-genai/commit/514cf37e73f27dd3d70745222f50a100b368c5dc))
* add live proactivity_audio and enable_affective_dialog ([a72f5ce](https://github.com/googleapis/go-genai/commit/a72f5ce369b8dfa77845dd818d2146c584919307))
* add multi-speaker voice config ([aae87a9](https://github.com/googleapis/go-genai/commit/aae87a9c251c20c0739dae9c2a5423847d1a9cd1))
* Add support for lat/long in search. ([0e2ba95](https://github.com/googleapis/go-genai/commit/0e2ba95e523e6733709146e6e6b776f8ea8011d3))
* Add Video FPS, and enable start/end_offset for MLDev ([fa403ac](https://github.com/googleapis/go-genai/commit/fa403ac4ff1908e71cfe695934d150c023fdb773))
* support customer-managed encryption key in cached content ([a8a6dc2](https://github.com/googleapis/go-genai/commit/a8a6dc2894ba4d037f1734a97dc457b54b68487e))
* Support Url Context Retrieval tool ([7bf9acc](https://github.com/googleapis/go-genai/commit/7bf9acc8bed7d38d8780e6a1c7548c90008c463e))


### Bug Fixes

* fix SendMessageStream when iterator callback returns false. fixes [#310](https://github.com/googleapis/go-genai/issues/310) ([08cf7d9](https://github.com/googleapis/go-genai/commit/08cf7d9c5bc9f50e2feb4093c5952b6668d7e36b))

## [1.5.0](https://github.com/googleapis/go-genai/compare/v1.4.0...v1.5.0) (2025-05-13)


### Features

* Add Send and SendStream to chats module. Related to [#295](https://github.com/googleapis/go-genai/issues/295) ([f2f8041](https://github.com/googleapis/go-genai/commit/f2f80410f7924eca0d59ee8ff02ff7f8ffae22ce))
* support display_name for Blob class when calling Vertex AI ([10b5438](https://github.com/googleapis/go-genai/commit/10b5438d997ea8ae05931dedf7037f369c149576))
* Support tuning checkpoints ([c65e033](https://github.com/googleapis/go-genai/commit/c65e0335471317f2fec29fe2161ef57ca31e3abe))

## [1.4.0](https://github.com/googleapis/go-genai/compare/v1.3.0...v1.4.0) (2025-05-08)


### Features

* Add `Tool.enterprise_web_search` field ([452d379](https://github.com/googleapis/go-genai/commit/452d379e1a9cffb722c34e038af89539855fdc69))
* Add support for Grounding with Google Maps ([76c6472](https://github.com/googleapis/go-genai/commit/76c6472eac47f6c5b1f8875d3d9d1fd198db3e77))
* enable input transcription for Gemini API. ([f1ccf67](https://github.com/googleapis/go-genai/commit/f1ccf67133ee0c929661e821790768775db3f9fc))


### Bug Fixes

* add retry logic for missing X-Goog-Upload-Status header for golang ([1a25f15](https://github.com/googleapis/go-genai/commit/1a25f159557ce461598483b144ab9adfe4c85a95))

## [1.3.0](https://github.com/googleapis/go-genai/compare/v1.2.0...v1.3.0) (2025-04-30)


### Features

* add models.delete and models.update to manage tuned models ([6f5bbed](https://github.com/googleapis/go-genai/commit/6f5bbed7ab1514d246befe4e8aa16c4244678b25))
* add NewPartFromFile for File type convenience. Related to [#281](https://github.com/googleapis/go-genai/issues/281) ([2ac0429](https://github.com/googleapis/go-genai/commit/2ac0429c634edca2396c272f27f013b4a960529a))
* add support for live grounding metadata ([9ce2ed9](https://github.com/googleapis/go-genai/commit/9ce2ed91ffbe781b513487ca29b86d95497e8f06))
* make min_property, max_property, min_length, max_length, example, patter fields available for Schema class when calling Gemini API ([b487724](https://github.com/googleapis/go-genai/commit/b48772435585584c9974b923d071fe567cd00366))
* Populate X-Server-Timeout header when a request timeout is set. ([8f446a0](https://github.com/googleapis/go-genai/commit/8f446a0a0c5ffe74ec00e32b0667d830596db49d))
* Support setting the default base URL in clients via SetDefaultBaseURLs() ([f465a20](https://github.com/googleapis/go-genai/commit/f465a2088c0d4a104f4edbd7197b64f1097fc1b8))


### Bug Fixes

* do not raise error for `default` field in Schema for Gemini API calls ([ec31e4b](https://github.com/googleapis/go-genai/commit/ec31e4b92afca2f167456ef5e8f775cfad198b8d))
* do not remove content parts with `Text` unset. ([b967057](https://github.com/googleapis/go-genai/commit/b967057d68ad8cd5385aa19b65b0648646cb8c00))
* **files:** deep copy config struct before modifying it. ([a6b0fd6](https://github.com/googleapis/go-genai/commit/a6b0fd6c47cfda6ce28d01a8119ae6f38e2214f4))

## [1.2.0](https://github.com/googleapis/go-genai/compare/v1.1.0...v1.2.0) (2025-04-23)


### Features

* add additional realtime input fields ([1190539](https://github.com/googleapis/go-genai/commit/11905391266e0ee01e7eff4ee68304bcc3654f36))
* Expose transcription configurations for audio in TS, and move generationConfig to the top level LiveConnectConfig ([ead7e49](https://github.com/googleapis/go-genai/commit/ead7e49e4e710a31bd87cf18d0f7d5925bae8662))
* support `default` field in Schema when users call Gemini API ([643eb80](https://github.com/googleapis/go-genai/commit/643eb801b141ab27e05d77678f179c9a1dc5407c))

## [1.1.0](https://github.com/googleapis/go-genai/compare/v1.0.0...v1.1.0) (2025-04-16)


### Features

* Add converters to support continuous sessions with a sliding window ([97bbba4](https://github.com/googleapis/go-genai/commit/97bbba4655ec1b754532c10d464ed037e7312158))
* add support for model_selection_config to GenerateContentConfig ([a44a6c7](https://github.com/googleapis/go-genai/commit/a44a6c78bb4e2bc614bcf526930338e1fd6b84a7))
* Add types for configurable speech detection ([658c17a](https://github.com/googleapis/go-genai/commit/658c17a226256decb52c59e595d360867cf987ea))
* Support audio transcription in Vertex Live API ([f09dfab](https://github.com/googleapis/go-genai/commit/f09dfab7de4a8bb4abf52302b0df3749a7e043a6))
* Support RealtimeInputConfig, and language_code in SpeechConfig in python ([f90a0ec](https://github.com/googleapis/go-genai/commit/f90a0ec3bd58759152b5c417c9d725cedbb98fe9))
* Update VertexRagStore ([62d582c](https://github.com/googleapis/go-genai/commit/62d582c9f2a0bd4149f6a87efd3b71886fa969ef))


### Bug Fixes

* **files:** use `io.ReadFull` to read the file. fixes [#237](https://github.com/googleapis/go-genai/issues/237) ([908c783](https://github.com/googleapis/go-genai/commit/908c78371f2c9e16b4bd43286b6e7ed95d02fa8e))
* Fix error "assignment to entry in nil map" of `Files.Upload()` when `config.HTTPOptions` is nil ([#235](https://github.com/googleapis/go-genai/issues/235)) ([05c0c49](https://github.com/googleapis/go-genai/commit/05c0c49512f56dd808408ddf555699af6b164ac3))
* fix MIME type error in UploadFromPath and add unit tests. fixes: [#247](https://github.com/googleapis/go-genai/issues/247) ([f851639](https://github.com/googleapis/go-genai/commit/f851639a7f5bc3d8392a8d2cee2e25ed0d42feda))

## [1.0.0](https://github.com/googleapis/go-genai/compare/v0.7.0...v1.0.0) (2025-04-09)


### ⚠ BREAKING CHANGES

* Support SendClientContent/SendRealtimeInput/SendToolResponse methods in Session struct and remove Send method
* Merge GenerationConfig to LiveConnectConfig. GenerationConfig is removed.
* Change NewContentFrom... functions role param type from string to Role and miscs docstring improvements
* Change some pointer to value type and value to pointer type

### Features

* Add domain to Web GroundingChunk ([183ac49](https://github.com/googleapis/go-genai/commit/183ac49d75bb8a84c95df6aba6b284761509e61e))
* Add generationComplete notification to Live ServerContent ([9a038b9](https://github.com/googleapis/go-genai/commit/9a038b96cc8e979649033a6636387329da443b26))
* Add session resumption to Live module ([4a92461](https://github.com/googleapis/go-genai/commit/4a92461832b60b7a4adf32d99f3a50651c4db50b))
* add session resumption. ([507137b](https://github.com/googleapis/go-genai/commit/507137bcbe76e8e2b4a7372038e3136fb4a36425))
* Add support for Chats streaming in Go SDK ([9ee0523](https://github.com/googleapis/go-genai/commit/9ee0523e4975ddced4b3918ada8bdea4c1a0787f))
* Add thinking_budget to ThinkingConfig for Gemini Thinking Models ([f811ee4](https://github.com/googleapis/go-genai/commit/f811ee48b67db553b7520bc417f366270415d95e))
* Add traffic type to GenerateContentResponseUsageMetadata ([601add2](https://github.com/googleapis/go-genai/commit/601add239ae6722ab84f9bfabe3b0d4a84bf7b42))
* Add types for configurable speech detection ([f4e1b11](https://github.com/googleapis/go-genai/commit/f4e1b118df97866e8b7b47baedde9470cb842ed0))
* Add types to support continuous sessions with a sliding window ([5d4f5d7](https://github.com/googleapis/go-genai/commit/5d4f5d7e5e3ce96f7876fc8a65ef49c5c796a6ad))
* Add UsageMetadata to LiveServerMessage ([4286c6b](https://github.com/googleapis/go-genai/commit/4286c6bf04adee388c4dcdc83c4fe5923558b573))
* expose generation_complete, input/output_transcription & input/output_audio_transcription to SDK for Vertex Live API ([0dbbc82](https://github.com/googleapis/go-genai/commit/0dbbc82a0f03c617d01726468993c58128016dca))
* Merge GenerationConfig to LiveConnectConfig. GenerationConfig is removed. ([65b7c1c](https://github.com/googleapis/go-genai/commit/65b7c1c51e6d954f3c2d61202f6d7b6ba5a8ceb1))
* Remove experimental warnings for generate_videos and operations ([2e4bb0b](https://github.com/googleapis/go-genai/commit/2e4bb0bb12f2eb3a88d4d125ed8bc6c8166e051f))
* Support files delete, get, list, download/ ([8e7b3fd](https://github.com/googleapis/go-genai/commit/8e7b3fd50775ab4ca11484a85a40166066e05f6a))
* Support files upload method ([ce790dd](https://github.com/googleapis/go-genai/commit/ce790ddd9b34c12c913634b890ba5fa01f86c18a))
* support media resolution ([825c81d](https://github.com/googleapis/go-genai/commit/825c81dbcb9eeff54f52052270e1f5d738fab39c))
* Support SendClientContent/SendRealtimeInput/SendToolResponse methods in Session struct and remove Send method ([c8ecaf4](https://github.com/googleapis/go-genai/commit/c8ecaf4ffa2c3f5ca59692af6711651966630729))
* use io.Reader in Upload function and add a new convenience function UploadFromPath. fixes [#222](https://github.com/googleapis/go-genai/issues/222) ([1c064e3](https://github.com/googleapis/go-genai/commit/1c064e3e15c75e987189cb4a65080a4aa087531d))


### Bug Fixes

* Change NewContentFrom... functions role param type from string to Role and miscs docstring improvements ([7810e07](https://github.com/googleapis/go-genai/commit/7810e074299bbd9c38160a995cc6df311a3e9e88))
* Change some pointer to value type and value to pointer type ([0d2ba97](https://github.com/googleapis/go-genai/commit/0d2ba97b813ad51f964306de4399cbdd777105eb))
* fix Add() dead loop ([afa2324](https://github.com/googleapis/go-genai/commit/afa23240ac30a0fafca7877d5034f34a3c187e91))
* Fix failing chat_test ([aebbdaa](https://github.com/googleapis/go-genai/commit/aebbdaa234b2a0552f738c593a46094e6016dedc))

## [0.7.0](https://github.com/googleapis/go-genai/compare/v0.6.0...v0.7.0) (2025-03-31)


### ⚠ BREAKING CHANGES

* Add error return type to Close() function
* consolidate NewUserContentFrom* and NewModelContentFrom* functions into NewContentFrom* to make API simpler
* Support quota project and migrate ClientConfig.Credential from google.Credentials to auth.Credential type.
* Change caches TTL field to duration type.
* rename ClientError and ServerError to APIError. fixes: #159

### Features

* Add Chats module for Go SDK (non-stream only) ([e7f75fd](https://github.com/googleapis/go-genai/commit/e7f75fdd931001e5e3e68c453201ce933a70f064))
* Add engine to VertexAISearch ([cc2ab5d](https://github.com/googleapis/go-genai/commit/cc2ab5dc7013f045d6d7393cc7cbd05988f767da))
* add IMAGE_SAFTY enum value to FinishReason ([cc6081a](https://github.com/googleapis/go-genai/commit/cc6081a7e781fb68a6cbcb89528de85c31c4fb6a))
* add MediaModalities for ModalityTokenCount ([0969afd](https://github.com/googleapis/go-genai/commit/0969afd3854fdec86e001f3412582aa95123286f))
* Add Veo 2 generate_videos support in Go SDK ([5321a25](https://github.com/googleapis/go-genai/commit/5321a25f0134b8b2d45ebdfb73544123044f96c7))
* allow title property to be sent to Gemini API. Gemini API now supports the title property, so it's ok to pass this onto both Vertex and Gemini API. ([8f27aba](https://github.com/googleapis/go-genai/commit/8f27aba6199bfac6205fb7e88883a5c6a1ee017e))
* consolidate NewUserContentFrom* and NewModelContentFrom* functions into NewContentFrom* to make API simpler ([e8608b1](https://github.com/googleapis/go-genai/commit/e8608b19f7bec5cb976095b2d5cdb69886ae6036))
* merge GenerationConfig into LiveConnectConfig ([96232de](https://github.com/googleapis/go-genai/commit/96232de67aa69af0f1e10625961765b13d3dbfc5))
* rename ClientError and ServerError to APIError. fixes: [#159](https://github.com/googleapis/go-genai/issues/159) ([12adbfa](https://github.com/googleapis/go-genai/commit/12adbfae781a1df63a32094895dc0b37baad32da))
* Save prompt safety attributes in dedicated field for generate_images ([eb3cfdc](https://github.com/googleapis/go-genai/commit/eb3cfdc8773b85bae648a90dddaa69435824a58b))
* support new UsageMetadata fields ([3a56c63](https://github.com/googleapis/go-genai/commit/3a56c632f11d703786cb546d4ced3ee7bbf84b39))
* Support quota project and migrate ClientConfig.Credential from google.Credentials to auth.Credential type. ([74c05fb](https://github.com/googleapis/go-genai/commit/74c05fbf68e3c35627d69720d3de733f0d38cbce))


### Bug Fixes

* Add error return type to Close() function ([673a7f7](https://github.com/googleapis/go-genai/commit/673a7f7e61cf4a3377e145d4aed8f54b7d90886f))
* Change caches TTL field to duration type. ([11271b4](https://github.com/googleapis/go-genai/commit/11271b4d888741d5dcaebbe9dea44daface9e198))
* fix list models API url ([036c4d3](https://github.com/googleapis/go-genai/commit/036c4d3e368c1184641e9e089056b57c875e2a10))
* fix response modality in streaming mode. fixes [#163](https://github.com/googleapis/go-genai/issues/163). fixes [#158](https://github.com/googleapis/go-genai/issues/158) ([996dac3](https://github.com/googleapis/go-genai/commit/996dac39f23dff4436dfea3f2badf414f9435338))
* missing zero value bug in setValueByPath. fixes [#196](https://github.com/googleapis/go-genai/issues/196) ([557c6d8](https://github.com/googleapis/go-genai/commit/557c6d8a8de80caf6999fc2ba2be166e140e8880))
* schema transformer logic fix. ([8017092](https://github.com/googleapis/go-genai/commit/8017092b7cfe42a44e5b4b09f4c934ac723618f4))
* use snake_case in embed_content request/response parsing. fixes [#174](https://github.com/googleapis/go-genai/issues/174) ([ba644e1](https://github.com/googleapis/go-genai/commit/ba644e19b03d948487da3b12f843fe32cb3b1851))


### Miscellaneous Chores

* release 0.7.0 ([06523b4](https://github.com/googleapis/go-genai/commit/06523b4d9b90c3dae5dba72331297c5c1d23e28d))

## [0.6.0](https://github.com/googleapis/go-genai/compare/v0.5.0...v0.6.0) (2025-03-19)


### ⚠ BREAKING CHANGES

* support duration type and remove NewPartFromVideoMetadata function
* Change *time.Time type to time.Time.
* remove error from the GenerateContentResponse.Text() return values and add more samples(text embedding, tokens, models)
* change GenerateImageConfig.NumberOfImages to value type. And add clearer error message and docstring to other APIs.
* Remove default role to "user" for GenerateContent and GenerateContentStream.

### Features

* Add base steps to EditImageConfig ([e3c8252](https://github.com/googleapis/go-genai/commit/e3c82523429d43684e898a10991fb86161f5f48f))
* Change *time.Time type to time.Time. ([d554a08](https://github.com/googleapis/go-genai/commit/d554a081fff30d0fec4395ef5d8dd936d81a5477))
* change GenerateImageConfig.NumberOfImages to value type. And add clearer error message and docstring to other APIs. ([a75a9ae](https://github.com/googleapis/go-genai/commit/a75a9ae4d7f782c8894b9c8bc7e9c44f93e71fe6))
* enable union type for Schema when calling Gemini API. ([2edcc55](https://github.com/googleapis/go-genai/commit/2edcc5560a89b76542d77566890911bf1a163795))
* Remove default role to "user" for GenerateContent and GenerateContentStream. ([74d4647](https://github.com/googleapis/go-genai/commit/74d46476678813c1888d89b0112c94f6fa0d3a2e))
* remove error from the GenerateContentResponse.Text() return values and add more samples(text embedding, tokens, models) ([1dc5c1c](https://github.com/googleapis/go-genai/commit/1dc5c1c95acb2f207632eeeeb8fa6d4cbb6a7df4))
* support duration type and remove NewPartFromVideoMetadata function ([b2a13ab](https://github.com/googleapis/go-genai/commit/b2a13ab16cfbd6b167d2541128a75ab059ffc044))
* Support global endpoint in go natively ([a29b806](https://github.com/googleapis/go-genai/commit/a29b806d89dd7ebddb44486c23cd51f79864029d))
* Support returned safety attributes for generate_images ([cc2bf1a](https://github.com/googleapis/go-genai/commit/cc2bf1aa581439b2d674966eed55caa580038a83))


### Bug Fixes

* Make month and day optional for PublicationDate. fixes [#141](https://github.com/googleapis/go-genai/issues/141) ([8a61516](https://github.com/googleapis/go-genai/commit/8a615165d2161f5be0efb0d7bf5f77570166b0b0))
* Remove unsupported parameter negative_prompt from Gemini API generate_images ([be2619d](https://github.com/googleapis/go-genai/commit/be2619d6d2304f680ae8f9b2b669a6799929988b))


### Miscellaneous Chores

* release 0.6.0 ([f636767](https://github.com/googleapis/go-genai/commit/f636767b3fdc4c4a186c9465fdc3cb2d950c158b))

## [0.5.0](https://github.com/googleapis/go-genai/compare/v0.4.0...v0.5.0) (2025-03-06)


### ⚠ BREAKING CHANGES

* change int64, float64 types to int32, unit32, float32 to prevent data loss
* remove ClientConfig.Timeout and add HTTPOptions to ...Config structs

### Features

* Add Headers field into HTTPOption struct ([5ec9ff4](https://github.com/googleapis/go-genai/commit/5ec9ff40ce4e9f3fd4625eab68dfbe5e9d259237))
* Add response_id and create_time to GenerateContentResponse ([f46d996](https://github.com/googleapis/go-genai/commit/f46d9969fe228dfa8703224fe36c2fcc8cd6540d))
* added Models.list() function ([6c2eae4](https://github.com/googleapis/go-genai/commit/6c2eae47aa6fb60cd2f6ae52744033359e0093ba))
* enable minItem, maxItem, nullable for Schema type when calling Gemini API. ([fb6c8a5](https://github.com/googleapis/go-genai/commit/fb6c8a528b195f07dae7b6130eee059a40d35803))
* enable quick accessor of executable code and code execution result in GenerateContentResponse ([21ca251](https://github.com/googleapis/go-genai/commit/21ca2516b27cbf51b4ab3486da9ca31f3a908204))
* remove ClientConfig.Timeout and add HTTPOptions to ...Config structs ([ba6c431](https://github.com/googleapis/go-genai/commit/ba6c43132ce8a2fcad1fdad48bc3f80b6ecb0a96))
* Support aspect ratio for edit_image ([06d554f](https://github.com/googleapis/go-genai/commit/06d554f78ce4b61cc113f5254c4f5b48415ce25e))
* support edit image and add sample for imagen ([f332cf2](https://github.com/googleapis/go-genai/commit/f332cf26e0c570cd2af4e797a01930ea55b096eb))
* Support Models.EmbedContent function ([a71f0a7](https://github.com/googleapis/go-genai/commit/a71f0a7a181181316e02f4fe21ad6acddae68c1b))


### Bug Fixes

* change int64, float64 types to int32, unit32, float32 to prevent data loss ([af83fa7](https://github.com/googleapis/go-genai/commit/af83fa7501b3e81102b35c1bffd76cdf68203d1b))
* log warning instead of throwing error for GenerateContentResponse.text() quick accessor when there are mixed types of parts. ([006e3af](https://github.com/googleapis/go-genai/commit/006e3af99fb568d89926bb6129b8d890e8f6a0db))


### Miscellaneous Chores

* release 0.5.0 ([14bdd8f](https://github.com/googleapis/go-genai/commit/14bdd8f9b7148c2aa588249415c29396c3b6217c))

## [0.4.0](https://github.com/googleapis/go-genai/compare/v0.3.0...v0.4.0) (2025-02-24)


### Features

* Add Imagen upscale_image support for Go ([8e2afe9](https://github.com/googleapis/go-genai/commit/8e2afe992bae5b30c6d9cd2bfecfc71f12c3f986))
* introduce usability functions to allow quick creation of user content and model content. ([12b5dee](https://github.com/googleapis/go-genai/commit/12b5dee0e6148aa00c5ee3516189e79dc07b1ab8))
* support list all caches in List and All functions ([addc388](https://github.com/googleapis/go-genai/commit/addc3880e38c6026117d91f8019959347469ef12))
* support Models .Get, .Update, .Delete ([e67cd8b](https://github.com/googleapis/go-genai/commit/e67cd8b2d619323bfce97a3b6306521799a6b4f9))


### Bug Fixes

* fix the civil.Date parsing in Citation struct. fixes [#106](https://github.com/googleapis/go-genai/issues/106) ([f530fcf](https://github.com/googleapis/go-genai/commit/f530fcf86fec626bd6bad88c72d26746acada4ff))
* missing context in request. fixes [#104](https://github.com/googleapis/go-genai/issues/104) ([747c5ef](https://github.com/googleapis/go-genai/commit/747c5ef9c781024b0f88f30c77ff382b35f6a52b))
* Remove request body when it's empty. ([cfc82e3](https://github.com/googleapis/go-genai/commit/cfc82e3ca5231506172c9258a1447a114a84ed96))

## [0.3.0](https://github.com/googleapis/go-genai/compare/v0.2.0...v0.3.0) (2025-02-12)


### Features

* Enable Media resolution for Gemini API. ([a22788b](https://github.com/googleapis/go-genai/commit/a22788bb061458bbd15c2fd1a8e2dfdf9e7a3fc8))
* support property_ordering in response_schema (fixes [#236](https://github.com/googleapis/go-genai/issues/236)) ([ac45038](https://github.com/googleapis/go-genai/commit/ac450381046cd673d6a76e04920fc610b182c2c0))

## [0.2.0](https://github.com/googleapis/go-genai/compare/v0.1.0...v0.2.0) (2025-02-05)


### Features

* Add enhanced_prompt to GeneratedImage class ([449f0fb](https://github.com/googleapis/go-genai/commit/449f0fbc1f57b5ce5e20eef587f67f2d0d93a889))
* Add labels for GenerateContent requests ([98231e5](https://github.com/googleapis/go-genai/commit/98231e5e7fa2483004841b50ceee841078e6d951))


### Bug Fixes

* remove unsupported parameter from Gemini API ([39c8868](https://github.com/googleapis/go-genai/commit/39c88682acbf554bad4d7a8ca92a854a7005052a))
* Use camel case for Go function parameters ([94765e6](https://github.com/googleapis/go-genai/commit/94765e68aef1258054711cc601e070e4ef7c80e5))

## [0.1.0](https://github.com/googleapis/go-genai/compare/v0.0.1...v0.1.0) (2025-01-29)


### ⚠ BREAKING CHANGES

* Make some numeric fields to pointer type and bool fields to value type, and rename ControlReferenceTypeControlType* constants

### Features

* [genai-modules][models] Add HttpOptions to all method configs for models. ([765c9b7](https://github.com/googleapis/go-genai/commit/765c9b7311884554c352ec00a0253c2cbbbf665c))
* Add Imagen generate_image support for Go SDK ([068fe54](https://github.com/googleapis/go-genai/commit/068fe541801ced806714662af023a481271402c4))
* Add support for audio_timestamp to types.GenerateContentConfig (fixes [#132](https://github.com/googleapis/go-genai/issues/132)) ([cfede62](https://github.com/googleapis/go-genai/commit/cfede6255a13b4977450f65df80b576342f44b5a))
* Add support for enhance_prompt to model.generate_image ([a35f52a](https://github.com/googleapis/go-genai/commit/a35f52a318a874935a1e615dbaa24bb91625c5de))
* Add ThinkingConfig to generate content config. ([ad73778](https://github.com/googleapis/go-genai/commit/ad73778cf6f1c6d9b240cf73fce52b87ae70378f))
* enable Text() and FunctionCalls() quick accessor for GenerateContentResponse ([3f3a450](https://github.com/googleapis/go-genai/commit/3f3a450954283fa689c9c19a29b0487c177f7aeb))
* Images - Added Image.mime_type ([3333511](https://github.com/googleapis/go-genai/commit/3333511a656b796065cafff72168c112c74de293))
* introducing HTTPOptions to Client ([e3d1d8e](https://github.com/googleapis/go-genai/commit/e3d1d8e6aa0cbbb3f2950c571f5c0a70b7ce8656))
* make Part, FunctionDeclaration, Image, and GenerateContentResponse classmethods argument keyword only ([f7d1043](https://github.com/googleapis/go-genai/commit/f7d1043bb791930d82865a11b83fea785e313922))
* Make some numeric fields to pointer type and bool fields to value type, and rename ControlReferenceTypeControlType* constants ([ee4e5a4](https://github.com/googleapis/go-genai/commit/ee4e5a414640226e9b685a7d67673992f2c63dee))
* support caches create/update/get/update in Go SDK ([0620d97](https://github.com/googleapis/go-genai/commit/0620d97e32b3e535edab8f3f470e08746ace4d60))
* support usability constructor functions for Part struct ([831b879](https://github.com/googleapis/go-genai/commit/831b879ea15a82506299152e9f790f34bbe511f9))


### Miscellaneous Chores

* Released as 0.1.0 ([e046125](https://github.com/googleapis/go-genai/commit/e046125c8b378b5acb05e64ed46c4aac51dd9456))


### Code Refactoring

* rename GenerateImage() to GenerateImage(), rename GenerateImageConfig to GenerateImagesConfig, rename GenerateImageResponse to GenerateImagesResponse, rename GenerateImageParameters to GenerateImagesParameters ([ebb231f](https://github.com/googleapis/go-genai/commit/ebb231f0c86bb30f013301e26c562ccee8380ee0))

## 0.0.1 (2025-01-10)


### Features

* enable response_logprobs and logprobs for Google AI ([#17](https://github.com/googleapis/go-genai/issues/17)) ([51f2744](https://github.com/googleapis/go-genai/commit/51f274411ea770fa8fc16ce316085310875e5d68))
* Go SDK Live module implementation for GoogleAI backend ([f88e65a](https://github.com/googleapis/go-genai/commit/f88e65a7f8fda789b0de5ecc4e2ed9d2bd02cc89))
* Go SDK Live module initial implementation for VertexAI. ([4d82dc0](https://github.com/googleapis/go-genai/commit/4d82dc0c478151221d31c0e3ccde9ac215f2caf2))


### Bug Fixes

* change string type to numeric types ([bfdc94f](https://github.com/googleapis/go-genai/commit/bfdc94fd1b38fb61976f0386eb73e486cc3bc0f8))
* fix README typo ([5ae8aa6](https://github.com/googleapis/go-genai/commit/5ae8aa6deec520f33d1746be411ed55b2b10d74f))
