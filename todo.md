# DevSync — V1 Development TODO

## Phase 0: Scope Definition

**Goal:** Lock V1 boundaries and avoid scope creep

* [+] Support only Node.js projects
* [+] Finalize CLI commands:

  * [+] `devsync init`
  * [+] `devsync capture`
  * [+] `devsync up`
  * [+] `devsync seal-env`
* [+] Define `.devsync/` directory structure
* [+] Define JSON schemas:

  * [+] `config.json`
  * [+] `runtime.json`
* [+] Finalize crypto approach:

  * [+] ChaCha20-Poly1305
  * [+] Key derivation (PBKDF2 or scrypt)

---

## Phase 1: CLI Core Setup (Go)

**Goal:** Build command-line interface foundation

* [+] Initialize Go module
* [+] Create `main.go`
* [+] Implement command routing system
* [+] Setup project structure:

  * [+] `/cmd`
  * [+] `/internal`
  * [+] `/pkg`
* [+] Basic argument parsing
* [+] Ensure extensibility for future commands

---

## Phase 2: Project Initialization (`devsync init`)

**Goal:** Initialize DevSync in a Node.js project

* [ ] Validate Node project (`package.json` exists)
* [ ] Create `.devsync/` directory
* [ ] Generate `config.json`
* [ ] Create or update `.gitignore`:

  * [ ] Ignore `.env`
  * [ ] Ignore `.devsync/env.enc`
* [ ] Generate `.env.example` (if `.env` exists)
* [ ] Handle re-initialization case
* [ ] Print next-step guidance

---

## Phase 3: Environment Capture (`devsync capture`)

**Goal:** Snapshot project dependencies

* [ ] Parse `package.json`
* [ ] Parse `package-lock.json` (if present)
* [ ] Extract dependencies
* [ ] Detect Node version (optional)
* [ ] Generate `.devsync/runtime.json`

---

## Phase 4: Environment Reconstruction (`devsync up`)

**Goal:** Recreate working environment

* [ ] Read `runtime.json`
* [ ] Validate Node installation
* [ ] Run dependency installation (`npm install`)
* [ ] Handle `.env`:

  * [ ] Auto unseal by default
  * [ ] Support `--no-unseal` flag
* [ ] Provide clear error messages
* [ ] Ensure idempotent behavior

---

## Phase 5: Secure Environment Handling (`seal-env`)

**Goal:** Encrypt sensitive environment variables

* [ ] Read `.env`
* [ ] Derive key from password
* [ ] Encrypt using ChaCha20-Poly1305
* [ ] Store encrypted file as `.devsync/env.enc`
* [ ] Store salt and nonce
* [ ] Add `.env` to `.gitignore`
* [ ] Implement decryption flow (used in `up`)

---

## Phase 6: Validation & Error Handling

**Goal:** Improve reliability and debugging

* [ ] Handle missing files gracefully
* [ ] Validate JSON formats
* [ ] Detect missing dependencies
* [ ] Provide clear CLI error messages
* [ ] Avoid silent failures

---

## Phase 7: Git Integration

**Goal:** Seamless workflow with Git

* [ ] Ensure `.devsync/` is tracked
* [ ] Ensure `.env` is ignored
* [ ] Validate project consistency before operations
* [ ] Suggest `devsync up` after clone (CLI message)

---

## Phase 8: Packaging & Distribution

**Goal:** Make DevSync usable globally

* [ ] Build binary (`go build`)
* [ ] Test executable usage
* [ ] Add binary to system PATH
* [ ] Verify global CLI usage

---

## Phase 9: Optional Enhancements

**Goal:** Improve developer experience

* [ ] Validate `.env.example` against `.env`
* [ ] Warn for missing environment variables
* [ ] Improve CLI UX messages

---

## V1 Success Criteria

* [ ] `devsync init` works on any Node project
* [ ] `devsync capture` generates accurate runtime snapshot
* [ ] `devsync up` sets up project in one command
* [ ] `.env` is securely encrypted and restored
* [ ] No global environment pollution
* [ ] Tool is stable and predictable

---

