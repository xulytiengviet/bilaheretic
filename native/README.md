# BilaHeretic Native — Sovereign AI Lab (v0.1.0-alpha)

Independent local AI runtime and research workbench. Inspired by Philipp Emanuel Weidmann's Heretic and the public literature on model interpretability. Not an official successor or a port of the original weight-editing engine.

## Run offline after provisioning
Install Go 1.22+ and Rust stable. Obtain a trusted llama.cpp native release and a lawfully licensed GGUF instruction model locally; record their exact revisions and SHA-256 hashes. Model weights are not bundled. Use two terminals:

    llama-server -m /path/to/model.gguf --alias bila-local --host 127.0.0.1 --port 8081 -c 4096

    cd native
    go run ./cmd/bila

Open http://127.0.0.1:8765 . The Go server forwards only text messages to the fixed local inference endpoint. No cloud credentials, telemetry, remote model download, shell execution or tools in this frontend. The model's native chat template and learned behavior remain intact. The application does not guarantee unrestricted answers, factuality or removal of model restrictions. For actual offline verification, disconnect networking or use an OS firewall (allow loopback); audit the separately installed engine and model. Never expose these unauthenticated services to a public network.

Windows: use llama-server.exe and quote model paths with spaces.

## Audit & numerical research (Rust, no dependencies)

    cargo test --offline --manifest-path audit/Cargo.toml
    cargo run --offline --manifest-path audit/Cargo.toml -- kl 0.5,0.5 0.6,0.4
    cargo run --offline --manifest-path audit/Cargo.toml -- trit 26
    cargo run --offline --manifest-path audit/Cargo.toml -- ring 107
    go run ./cmd/bila hash /path/to/model.gguf
    go test ./...

KL measures distribution divergence in nats, not intelligence. Inputs must be normalized distributions in matching token order. Positive mass against zero yields infinity. Trit encodes integers 0..26 via centered balanced ternary (offset 13), not a CVNSS4.0 syllable codec. Ring maps Z/108 to unit circle coordinates and residues modulo 4 and 27, a mathematical prototype only.

## Architecture
- Rust: reproducible numerical audit, trit/ring prototypes.
- Go: loopback-only web runtime, bounded requests, no redirects/proxy, SHA-256 streaming manifest command.
- C/C++: separately installed llama.cpp GGUF inference backend.
- JavaScript: local browser chat, no external scripts, no persistence.
- Future: consented evaluation datasets in Vietnamese, factuality, calibration, over-refusal on harmless prompts, robustness and independent safety tests; CVNSS4.0 converter adapter only after licensing and round-trip verification.

## Provenance and license
Original upstream: https://github.com/p-e-w/heretic ; retained upstream history at cd315cbceb0232755a1e4402ac42a5ffb10398e1. Original AGPL-3.0 license remains; new native files are offered under AGPL-3.0-or-later. llama.cpp and models have separate licenses. No third-party model weights or converter code included.
Reference: https://arxiv.org/abs/2406.11717 (research context).
No claims of parity with Heretic, GPU benchmarks, CVNSS4.0 integration or independent certification. Current scope is an alpha local chat and audit toolkit.
