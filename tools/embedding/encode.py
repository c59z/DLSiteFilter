"""Read a batch of Japanese strings and write their sentence vectors as JSON."""
import hashlib
import json
import os
from pathlib import Path
import sys

os.environ.setdefault("HF_HUB_DISABLE_XET", "1")
os.environ.setdefault("HF_HUB_DISABLE_TELEMETRY", "1")
os.environ.setdefault("HF_HUB_DOWNLOAD_TIMEOUT", "120")

from huggingface_hub import snapshot_download
from sentence_transformers import SentenceTransformer
import torch


MODEL = "sonoisa/sentence-luke-japanese-base-lite"
REVISION = "077a25faeb919d233b27e7864cc7467e523c7443"
DIRECTORY = Path(__file__).resolve().parents[2] / ".local" / "embedding-model" / REVISION
FILES = [
    "1_Pooling/config.json", "added_tokens.json", "config.json",
    "config_sentence_transformers.json", "entity_vocab.json", "model.safetensors",
    "modules.json", "sentence_bert_config.json", "sentencepiece.bpe.model",
    "special_tokens_map.json", "tokenizer_config.json",
]
CHECKSUMS = {
    "model.safetensors": "c0e8433fd8edd3af3185f09f95c6b2ba4449fe06dd419033f42f38a0517440cb",
    "sentencepiece.bpe.model": "d8b73a5e054936c920cf5b7d1ec21ce9c281977078269963beb821c6c86fbff7",
}


def prepare_model() -> None:
    if not all((DIRECTORY / name).is_file() for name in FILES):
        snapshot_download(
            MODEL, revision=REVISION, local_dir=DIRECTORY,
            allow_patterns=FILES, max_workers=3, token=False,
        )
    for name, expected in CHECKSUMS.items():
        with (DIRECTORY / name).open("rb") as file:
            if hashlib.file_digest(file, "sha256").hexdigest() != expected:
                raise ValueError(f"Invalid model file: {DIRECTORY / name}")


def main() -> None:
    texts = json.load(sys.stdin.buffer)
    prepare_model()
    torch.set_num_threads(min(4, os.cpu_count() or 1))
    model = SentenceTransformer(
        str(DIRECTORY), device="cpu", local_files_only=True,
        trust_remote_code=False, model_kwargs={"use_safetensors": True},
    )
    vectors = model.encode(texts, batch_size=16, show_progress_bar=False)
    json.dump(vectors.tolist(), sys.stdout, allow_nan=False, separators=(",", ":"))


if __name__ == "__main__":
    main()
