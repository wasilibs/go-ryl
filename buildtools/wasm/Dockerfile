FROM rust:1-slim AS wasm

RUN apt-get update && apt-get install -y binaryen curl wabt
ADD buildtools/wasm/version.txt version.txt

RUN mkdir -p /workspace && curl -L https://github.com/owenlamont/ryl/archive/refs/tags/$(cat version.txt | awk '{$1=$1};1').tar.gz | tar -xz --strip-components 1 -C /workspace
WORKDIR /workspace

RUN rustup target add wasm32-wasip1-threads

# Exporting chdir makes wasi-libc link its cwd-aware path resolution, which
# reads __wasilibc_cwd. Without it, relative paths resolve against "/".
ENV RUSTFLAGS="-C link-arg=--export=__wasilibc_cwd -C link-arg=--export=chdir -C link-arg=--export=malloc -C opt-level=s"
ENV CARGO_PROFILE_RELEASE_STRIP=false

SHELL ["/bin/bash", "-c"]

RUN cargo update && cargo fetch --target wasm32-wasip1-threads

# bytecount uses wasm SIMD unconditionally on wasm32, which wasm2go does not
# support. With fat LTO, it also causes simd128 to be enabled for the entire
# module. Patch out its wasm32 code path to use the portable implementation.
RUN set -euo pipefail; \
    if bytecount_id=$(cargo pkgid bytecount 2> /dev/null); then \
      bytecount_src=$(echo "$CARGO_HOME"/registry/src/*/"bytecount-${bytecount_id##*@}"); \
      cp -r "$bytecount_src" /bytecount; \
      grep -q 'target_arch = "wasm32"' /bytecount/src/lib.rs; \
      sed -i 's/target_arch = "wasm32"/target_arch = "wasm32-disabled"/' /bytecount/src/lib.rs; \
      printf '\n[patch.crates-io]\nbytecount = { path = "/bytecount" }\n' >> Cargo.toml; \
    fi

# std::process::id panics on WASI. ryl only uses it to make temporary file
# names unique across processes, so replace it with a random per-process value.
RUN set -euo pipefail; \
    files=$(grep -rlF --include='*.rs' 'std::process::id()' src crates || true); \
    if [[ -n "$files" ]]; then \
      sed -i 's#std::process::id()#{ static PROCESS_ID: std::sync::OnceLock<u32> = std::sync::OnceLock::new(); *PROCESS_ID.get_or_init(|| { use std::hash::BuildHasher; std::collections::hash_map::RandomState::new().hash_one(0u8) as u32 }) }#g' $files; \
    fi; \
    if grep -rnF --include='*.rs' 'process::id()' src crates; then \
      echo "unpatched process::id calls remain" >&2; \
      exit 1; \
    fi

RUN cargo build --release --target wasm32-wasip1-threads --no-default-features

RUN set -euo pipefail; for f in target/wasm32-wasip1-threads/release/*.wasm; do wasm-opt -o "target/$(basename $f)" --flatten --rereloop --converge -Os "$f"; done

RUN set -euo pipefail; for f in target/*.wasm; do \
      pages=$(wasm-objdump -x "$f" | grep -oE 'initial=[0-9]+' | head -1 | grep -oE '[0-9]+'); \
      printf '// Code generated from %s. DO NOT EDIT.\n\npackage wasm2go\n\nconst initialPages = %s\n' "$(basename "$f")" "$pages" > "${f%.wasm}.memory.go"; \
    done

FROM golang:1.27-trixie

COPY --from=wasm /workspace/target/*.wasm /build/
COPY --from=wasm /workspace/target/*.memory.go /build/
SHELL ["/bin/bash", "-c"]
RUN set -euo pipefail; for f in /build/*.wasm; do go run github.com/ncruces/wasm2go@v0.4.10 -unsafe < "$f" > "$f".go; sed -i '1i //go:build !codeanalysis' "$f".go; done

CMD ["bash", "-c", "cp /build/*.go /out/"]
