FROM rust:1-slim

RUN apt-get update && apt-get install -y binaryen curl git wabt
ADD buildtools/wasm/version.txt version.txt

RUN mkdir -p /workspace && curl -L https://github.com/owenlamont/ryl/archive/refs/tags/$(cat version.txt | awk '{$1=$1};1').tar.gz | tar -xz --strip-components 1 -C /workspace
WORKDIR /workspace

RUN rustup target add wasm32-wasip1-threads

# Exporting chdir makes wasi-libc link its cwd-aware path resolution, which
# reads __wasilibc_cwd. Without it, relative paths resolve against "/".
ENV RUSTFLAGS="-C link-arg=--export=__wasilibc_cwd -C link-arg=--export=chdir -C link-arg=--export=malloc -C opt-level=s"
ENV CARGO_PROFILE_RELEASE_STRIP=false

SHELL ["/bin/bash", "-c"]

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

# Let the host join Rayon's workers when the WASI command exits.
COPY buildtools/wasm/rayon.patch /rayon.patch
RUN set -euo pipefail; \
    cargo fetch --locked --target wasm32-wasip1-threads; \
    id=$(cargo pkgid rayon-core); \
    cp -r "$CARGO_HOME"/registry/src/*/"rayon-core-${id##*@}" /rayon-core; \
    git -C /rayon-core apply /rayon.patch

RUN cargo --config 'paths = ["/rayon-core"]' build --locked --release --target wasm32-wasip1-threads --no-default-features --bin ryl
RUN wasm-opt -Os target/wasm32-wasip1-threads/release/ryl.wasm -o target/ryl.wasm

# The main module and all worker instances import the same shared memory.
# Match the limits in the Rust binary as they can change between releases.
RUN set -euo pipefail; \
    wasm-objdump -x target/ryl.wasm | \
    sed -nE 's/.*initial=([0-9]+) max=([0-9]+) shared <- env\.memory$/(module (memory (export "memory") \1 \2 shared))/p' | \
    wat2wasm --enable-threads - -o target/memory.wasm

CMD ["cp", "target/ryl.wasm", "target/memory.wasm", "/out/"]
