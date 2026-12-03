# Codex × OpenCode Connector

<p align="center">
  <img src="assets/banner.svg" alt="Codex × OpenCode Connector" width="100%">
</p>

**Jadikan OpenCode sebagai worker coding untuk Codex — lewat MCP, Git worktree terisolasi, dan verifikasi yang bisa diperiksa.**

> Dokumentasi lengkap tersedia dalam bahasa Inggris di [`README.md`](README.md) dan [`docs/`](docs/). Halaman ini ringkasan untuk pembaca Indonesia.

## Apa ini?

Connector ini adalah MCP server lokal yang membuat Codex bisa mendelegasikan tugas coding ke OpenCode.

```text
Anda
 │
 ▼
Codex (orchestrator) ── MCP ──► codex-opencode-executor ── HTTP ──► opencode serve
                                                                        │
                                                                        ▼
                                                                model + tools + worktree
```

- **Codex** tetap memegang arsitektur, review, dan integrasi.
- **OpenCode** mengerjakan implementasi di sesi dan context-nya sendiri.
- **Connector** menyediakan tool `handoff_*`, job yang tahan restart, worktree Git, diff, dan verifikasi.
- **Tidak ada auto-merge.** Codex harus review dan integrasi sendiri.

## Quick start

Prasyarat:

- Codex CLI dengan dukungan MCP STDIO lokal
- OpenCode yang sudah terautentikasi ke provider
- Git
- Go 1.26.3+ (untuk build dari source)

```bash
git clone https://github.com/ZaydZaidan/Codex---Opencode-Connector.git
cd Codex---Opencode-Connector
make build

codex mcp add codex-opencode-executor \
  --env OPENCODE_MODE=local \
  --env CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL=opencode-go/deepseek-v4.1-flash \
  --env CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT=build \
  --env CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE=inherit \
  --env CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE=auto \
  -- "$(pwd)/bin/codex-opencode-executor"
```

Restart Codex, buka `/mcp`, lalu panggil:

```text
handoff_health
```

Hasil yang diharapkan:

```json
{ "ok": true, "message": "opencode server is reachable" }
```

## Alur kerja singkat

```text
handoff_execute   → buat worktree + sesi, kirim prompt, tunggu worker
handoff_check     → cek status / minta izin
handoff_review    → file berubah, commit, diff stat
handoff_diff      → patch
handoff_verify    → jalankan test/command eksplisit
handoff_cleanup   → hapus worktree setelah integrasi
```

Contoh prompt ke Codex:

```text
Gunakan handoff_execute untuk menambahkan fungsi add(a, b) di math.js,
test node:test di math.test.js, jalankan test, lalu commit.
```

## Fitur utama

- 16 tool MCP: health, models, sessions, create, fire, execute, check, review, cancel, workspace, diff, verify, cleanup, permission reply, question reply.
- Mode `local` (otomatis menjalankan `opencode serve`) dan `remote`.
- Isolasi `auto`, `worktree`, atau `none`.
- Dukungan OpenCode v2 dan fallback v1.
- Job persisten dan recovery setelah restart.
- Peak/off-peak model routing untuk DeepSeek Go.
- Dokumentasi lengkap, contoh config, script install, dan verifikasi.

## Dokumentasi

| Topik | Link |
| --- | --- |
| Instalasi | [docs/installation.md](docs/installation.md) |
| Quick start | [docs/quickstart.md](docs/quickstart.md) |
| Konfigurasi | [docs/configuration.md](docs/configuration.md) |
| Arsitektur | [docs/architecture.md](docs/architecture.md) |
| Referensi tool MCP | [docs/mcp-tools.md](docs/mcp-tools.md) |
| Workflow orchestrator | [docs/workflows.md](docs/workflows.md) |
| Routing model | [docs/model-routing.md](docs/model-routing.md) |
| Troubleshooting | [docs/troubleshooting.md](docs/troubleshooting.md) |
| FAQ | [docs/faq.md](docs/faq.md) |

## Lisensi

MIT. Lihat [LICENSE](LICENSE) dan [NOTICE](NOTICE).

Proyek ini adalah proyek komunitas independen, tidak berafiliasi dengan OpenAI, OpenCode, atau provider model mana pun.
