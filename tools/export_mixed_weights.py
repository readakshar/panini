#!/usr/bin/env python3
"""Export Model C checkpoints with configurable per-tensor FP32/INT8 precision
and run quantization parity gates (zero retraining).

Format v2 safetensors layout (loaded by seqenc.matrix_auto / vector_auto):
  - INT8 2D tensors:  `<name>.q` (I8) + `<name>.scale` (F32, per output row)
  - FP32 2D tensors:  `<name>` (F32, bare name)
  - FP32 1D tensors:  `<name>.fp32` (F32) or `<name>` (pure FP32)
  - `__metadata__`:   format, format_version="2", precision, fp32_tensors
"""
from __future__ import annotations

import argparse
import hashlib
import json
import math
import struct
import sys
from pathlib import Path

import numpy as np
import torch
from safetensors.torch import load_file

EMBEDDING_PREFIXES = (
    "input.phoneme.weight",
    "input.accent.weight",
    "heads.spell.weight",
    "heads.kind.weight",
    "heads.rule.weight",
)
PATH_HEAD_PREFIXES = ("heads.path.",)
ALL_HEAD_PREFIXES = (
    "heads.path.",
    "heads.arc.",
    "heads.damage.",
    "heads.none.",
    "heads.mlm.",
    "heads.accent.",
    "heads.boundary.",
)

RECIPES: dict[str, tuple[str, ...]] = {
    "w8a32": (),
    "path-fp32": PATH_HEAD_PREFIXES,
    "path-emb-fp32": PATH_HEAD_PREFIXES + EMBEDDING_PREFIXES,
    "heads-emb-fp32": ALL_HEAD_PREFIXES + EMBEDDING_PREFIXES,
    "fp32": ("",),
}


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def keep_fp32(name: str, prefixes: tuple[str, ...]) -> bool:
    return any(name.startswith(p) for p in prefixes)


def quantize_mixed_state(
    state: dict[str, torch.Tensor], fp32_prefixes: tuple[str, ...]
) -> tuple[dict[str, torch.Tensor], dict[str, torch.Tensor], list[str], list[str]]:
    """Quantize 2D tensors not matching `fp32_prefixes` to per-row symmetric INT8."""
    packed: dict[str, torch.Tensor] = {}
    dequant: dict[str, torch.Tensor] = {}
    fp32_2d: list[str] = []
    w8_2d: list[str] = []
    pure_fp32 = fp32_prefixes == ("",)

    for name, raw in state.items():
        t = raw.detach().cpu().float().contiguous()
        if t.ndim >= 2:
            if keep_fp32(name, fp32_prefixes):
                packed[name] = t
                dequant[name] = t
                fp32_2d.append(name)
            else:
                flat = t.reshape(t.shape[0], -1)
                peak = flat.abs().amax(1)
                scale = torch.where(peak > 0, peak / 127.0, torch.ones_like(peak))
                q = torch.round(flat / scale[:, None]).clamp(-127, 127).to(torch.int8).reshape(t.shape)
                packed[name + ".q"] = q.contiguous()
                packed[name + ".scale"] = scale.contiguous()
                dequant[name] = (q.float().reshape(t.shape[0], -1) * scale[:, None]).reshape(t.shape)
                w8_2d.append(name)
        else:
            key = name if pure_fp32 else name + ".fp32"
            packed[key] = t
            dequant[name] = t

    return packed, dequant, sorted(fp32_2d), sorted(w8_2d)


def dequantize_mixed_state(packed: dict[str, torch.Tensor]) -> dict[str, torch.Tensor]:
    """Reconstruct FP32 state_dict from any v1/v2 pure-FP32, W8A32, or mixed checkpoint."""
    result: dict[str, torch.Tensor] = {}
    for name, t in packed.items():
        if name.endswith(".q"):
            key = name[:-2]
            scale = packed[key + ".scale"]
            result[key] = (t.float().reshape(t.shape[0], -1) * scale[:, None]).reshape(t.shape)
        elif name.endswith(".scale"):
            continue
        elif name.endswith(".fp32"):
            result[name[:-5]] = t.float()
        else:
            result[name] = t.float()
    return result


def wilson_ci(k: int, n: int, z: float = 1.959963984540054) -> tuple[float, float]:
    if n == 0:
        return (0.0, 0.0)
    p = k / n
    denom = 1.0 + z * z / n
    center = (p + z * z / (2.0 * n)) / denom
    half = z * math.sqrt((p * (1.0 - p) + z * z / (4.0 * n)) / n) / denom
    return (max(0.0, center - half), min(1.0, center + half))


def save_deterministic_safetensors(
    tensors: dict[str, torch.Tensor], out: Path, metadata: dict[str, str]
) -> None:
    """Write a canonical safetensors file with sorted F32-first layout and deterministic SHA-256."""
    dtype_map = {torch.float32: ("F32", 4), torch.int8: ("I8", 1)}
    ordered = sorted(
        tensors.items(),
        key=lambda kv: (0 if kv[1].dtype == torch.float32 else 1, kv[0]),
    )
    header: dict = {"__metadata__": dict(sorted(metadata.items()))}
    chunks: list[bytes] = []
    offset = 0
    for name, tensor in ordered:
        t = tensor.detach().cpu().contiguous()
        st_dtype, itemsize = dtype_map[t.dtype]
        raw = t.numpy().tobytes()
        assert len(raw) == t.numel() * itemsize
        end = offset + len(raw)
        header[name] = {"dtype": st_dtype, "shape": list(t.shape), "data_offsets": [offset, end]}
        chunks.append(raw)
        offset = end
    hdr_bytes = json.dumps(header, separators=(",", ":")).encode("utf-8")
    pad = (-len(hdr_bytes)) % 8
    if pad:
        hdr_bytes += b" " * pad
    out.parent.mkdir(parents=True, exist_ok=True)
    with out.open("wb") as f:
        f.write(struct.pack("<Q", len(hdr_bytes)))
        f.write(hdr_bytes)
        for chunk in chunks:
            f.write(chunk)


def export_checkpoint(
    src: Path,
    out: Path,
    recipe: str,
    custom_prefixes: list[str] | None = None,
) -> dict:
    state = load_file(str(src))
    if custom_prefixes is not None:
        prefixes = tuple(p.strip() for p in custom_prefixes if p.strip())
        precision_label = "custom"
    else:
        prefixes = RECIPES[recipe]
        precision_label = recipe

    packed, dequant, fp32_2d, w8_2d = quantize_mixed_state(state, prefixes)
    metadata = {
        "format": "panini-seqenc",
        "format_version": "2",
        "precision": precision_label,
        "fp32_tensors": ",".join(fp32_2d),
    }
    save_deterministic_safetensors(packed, out, metadata=metadata)

    # Reload round-trip verification
    reloaded = dequantize_mixed_state(load_file(str(out)))
    assert set(reloaded.keys()) == set(state.keys()), "tensor key mismatch on reload"
    for k in state:
        assert torch.equal(reloaded[k], dequant[k]), f"reload mismatch on {k}"

    fp32_params = sum(state[k].numel() for k in fp32_2d)
    w8_params = sum(state[k].numel() for k in w8_2d)
    total_params = sum(t.numel() for t in state.values())
    summary = {
        "source": str(src),
        "output": str(out),
        "sha256": sha256_file(out),
        "bytes": out.stat().st_size,
        "precision": precision_label,
        "fp32_matrices": len(fp32_2d),
        "w8_matrices": len(w8_2d),
        "fp32_2d_params": fp32_params,
        "w8_2d_params": w8_params,
        "total_params": total_params,
        "fp32_2d_share_pct": round(100.0 * fp32_params / max(total_params, 1), 4),
        "fp32_tensors": fp32_2d,
    }
    return summary


@torch.inference_mode()
def generate_parity_vectors(
    stage5_dir: Path,
    base_parity: Path,
    weights_path: Path,
    out_parity: Path,
    key_name: str = "mixed",
) -> dict:
    """Compute exact CPU PyTorch outputs on the 20 parity vectors for `weights_path`."""
    sys.path.insert(0, str(stage5_dir))
    import models  # type: ignore

    dtypes = {
        "torch.int64": torch.int64,
        "torch.float32": torch.float32,
        "torch.bool": torch.bool,
        "torch.uint8": torch.uint8,
    }

    def tl(x):
        return torch.tensor(x["values"], dtype=dtypes[x["dtype"]]).reshape(x["shape"])

    def tj(t):
        return {"dtype": str(t.dtype), "shape": list(t.shape), "values": t.detach().cpu().reshape(-1).tolist()}

    torch.set_num_threads(1)
    torch.use_deterministic_algorithms(True)
    doc = json.loads(base_parity.read_text())
    model = models.Model("C").eval()
    model.load_state_dict(dequantize_mixed_state(load_file(str(weights_path))))

    max_cand_err = 0.0
    max_dmg_err = 0.0
    top1_total = 0
    top1_agree = 0
    out_vectors = []
    for v in doc["vectors"]:
        b = {k: tl(t) for k, t in v["input"].items()}
        out = model(b)
        costs = model.arc_cost_table(b)

        fp32_cand = tl(v["fp32"]["candidate"])
        fp32_dmg = tl(v["fp32"]["damage"])
        mix_cand = out["candidate"].float()
        mix_dmg = out["damage"].float()
        valid = fp32_cand > -9e3
        if valid.any():
            max_cand_err = max(max_cand_err, float((fp32_cand - mix_cand)[valid].abs().max()))
        max_dmg_err = max(max_dmg_err, float((fp32_dmg - mix_dmg).abs().max()))
        has = b["candidate_mask"].any(1)
        top1_total += int(has.sum())
        top1_agree += int((fp32_cand.argmax(1) == mix_cand.argmax(1))[has].sum())

        nv = dict(v)
        nv[key_name] = {k: tj(t.float()) for k, t in out.items()}
        nv[f"arc_costs_{key_name}"] = tj(costs)
        out_vectors.append(nv)

    out_doc = dict(doc, vectors=out_vectors, mixed_weights=str(weights_path), mixed_sha256=sha256_file(weights_path))
    out_parity.parent.mkdir(parents=True, exist_ok=True)
    out_parity.write_text(json.dumps(out_doc))
    return {
        "vectors": len(out_vectors),
        "top1_agree": top1_agree,
        "top1_total": top1_total,
        "max_cand_err_vs_fp32": max_cand_err,
        "max_dmg_err_vs_fp32": max_dmg_err,
        "parity_path": str(out_parity),
    }


@torch.inference_mode()
def evaluate_parity_gate(
    stage5_dir: Path,
    fp32_path: Path,
    quant_path: Path,
    clean_limit: int = 0,
    ocr_limit: int = 2500,
    margin_thresh: float = 0.04718,
    damage_thresh: float = 0.02822,
    batch_size: int = 64,
) -> dict:
    """Measure G3/G4/G5 quantization fidelity against FP32 on clean report-fold & hard_ocr."""
    sys.path.insert(0, str(stage5_dir))
    import common  # type: ignore
    import dataset  # type: ignore
    import models  # type: ignore

    torch.set_num_threads(min(16, torch.get_num_threads() or 8))
    manifest = common.load_manifest()
    report_books = set(manifest["policy"]["folds"]["report"])

    clean_rows = [
        r
        for r in common.iter_rows(manifest, "dev")
        if r.get("dev_role") == "scored_19" and r["book"] in report_books and len(r["ids"]) <= 512
    ]
    clean_rows.sort(key=lambda r: common.stable(r["id"]))
    if clean_limit > 0:
        clean_rows = clean_rows[:clean_limit]
    clean_rows.sort(key=lambda r: len(r["ids"]))

    ocr_rows = [r for r in common.iter_rows(manifest, "hard_ocr") if len(r["ids"]) <= 512]
    if ocr_limit > 0:
        ocr_rows = ocr_rows[:ocr_limit]
    ocr_rows.sort(key=lambda r: len(r["ids"]))

    m_fp32 = models.Model("C").eval()
    m_fp32.load_state_dict(load_file(str(fp32_path)))
    m_q = models.Model("C").eval()
    m_q.load_state_dict(dequantize_mixed_state(load_file(str(quant_path))))

    col = dataset.Collator()

    def score_split(rows: list[dict]) -> dict:
        n = agree = flipped = 0
        cand_errs: list[torch.Tensor] = []
        dmg_errs: list[torch.Tensor] = []
        arc_errs: list[torch.Tensor] = []
        for i in range(0, len(rows), batch_size):
            b = col(rows[i : i + batch_size])
            o0 = m_fp32(b)
            o1 = m_q(b)
            c0, d0, a0 = o0["candidate"], o0["damage"], o0["arc"]
            c1, d1, a1 = o1["candidate"], o1["damage"], o1["arc"]
            has = b["candidate_mask"].any(1)
            ok = c0 > -9e3
            i0 = c0.argmax(1)
            i1 = c1.argmax(1)
            n += int(has.sum())
            agree += int((i0 == i1)[has].sum())

            def accept(c, d, idx):
                top2 = c.topk(2, 1).values
                return (idx > 0) & ((top2[:, 0] - top2[:, 1]) >= margin_thresh) & (torch.sigmoid(d) < damage_thresh)

            g0 = accept(c0, d0, i0)
            g1 = accept(c1, d1, i1)
            flipped += int(((g0 != g1) | (g0 & (i0 != i1)))[has].sum())
            if ok.any():
                cand_errs.append((c0 - c1)[ok].abs())
            dmg_errs.append((d0 - d1).abs())
            if a0.numel():
                arc_errs.append((a0 - a1).abs())

        ce = torch.cat(cand_errs).numpy() if cand_errs else np.zeros(1)
        de = torch.cat(dmg_errs).numpy() if dmg_errs else np.zeros(1)
        ae = torch.cat(arc_errs).numpy() if arc_errs else np.zeros(1)
        lo, hi = wilson_ci(agree, n)
        return {
            "verses": len(rows),
            "tokens_with_candidates": n,
            "top1_agree": agree,
            "top1_changes": n - agree,
            "top1_agreement_pct": round(100.0 * agree / max(n, 1), 4),
            "wilson_95_ci_pct": [round(100.0 * lo, 4), round(100.0 * hi, 4)],
            "decisions_flipped": flipped,
            "decision_flip_pct": round(100.0 * flipped / max(n, 1), 4),
            "cand_err_p99": round(float(np.quantile(ce, 0.99)), 5),
            "cand_err_max": round(float(ce.max()), 5),
            "damage_err_max": round(float(de.max()), 5),
            "arc_err_max": round(float(ae.max()), 5),
        }

    clean = score_split(clean_rows)
    ocr = score_split(ocr_rows)
    gates = {
        "G3_clean_top1_lb_ge_99_8": clean["wilson_95_ci_pct"][0] >= 99.8,
        "G4_clean_cand_p99_le_0_12": clean["cand_err_p99"] <= 0.12,
        "G4_clean_cand_max_le_0_35": clean["cand_err_max"] <= 0.35,
        "G4_clean_damage_max_le_0_35": clean["damage_err_max"] <= 0.35,
        "G5_clean_decision_flip_le_0_15": clean["decision_flip_pct"] <= 0.15,
        "ocr_top1_ge_99_8": ocr["top1_agreement_pct"] >= 99.8,
    }
    return {"clean": clean, "ocr": ocr, "gates": gates, "all_passed": all(gates.values())}


def main() -> int:
    ap = argparse.ArgumentParser(description="Export mixed FP32/INT8 Model C checkpoints and verify parity.")
    ap.add_argument("--src", type=Path, required=True, help="FP32 weights.safetensors")
    ap.add_argument("--out", type=Path, required=True, help="Output safetensors path")
    ap.add_argument("--recipe", choices=sorted(RECIPES.keys()), default="path-emb-fp32")
    ap.add_argument("--fp32-prefixes", type=str, default=None, help="Comma-separated FP32 tensor prefixes")
    ap.add_argument("--stage5-dir", type=Path, default=None, help="Stage 5 workspace for parity/gate evaluation")
    ap.add_argument("--base-parity", type=Path, default=None, help="Existing 20-vector parity.json")
    ap.add_argument("--out-parity", type=Path, default=None, help="Write updated 20-vector parity.json")
    ap.add_argument("--gate", action="store_true", help="Run G3/G4/G5 parity gate on clean + hard_ocr")
    ap.add_argument("--clean-limit", type=int, default=0, help="Max clean report-fold verses (0=all)")
    ap.add_argument("--ocr-limit", type=int, default=2500, help="Max hard_ocr verses")
    ap.add_argument("--strict-gate", action="store_true", help="Exit non-zero if any parity gate fails")
    ap.add_argument("--report-json", type=Path, default=None, help="Write JSON summary report")
    args = ap.parse_args()

    custom = args.fp32_prefixes.split(",") if args.fp32_prefixes is not None else None
    report: dict = {"export": export_checkpoint(args.src, args.out, args.recipe, custom)}

    if args.out_parity is not None:
        if args.stage5_dir is None or args.base_parity is None:
            ap.error("--out-parity requires --stage5-dir and --base-parity")
        report["parity_vectors"] = generate_parity_vectors(
            args.stage5_dir, args.base_parity, args.out, args.out_parity
        )

    if args.gate:
        if args.stage5_dir is None:
            ap.error("--gate requires --stage5-dir")
        report["gate"] = evaluate_parity_gate(
            args.stage5_dir, args.src, args.out, clean_limit=args.clean_limit, ocr_limit=args.ocr_limit
        )

    text = json.dumps(report, indent=2)
    print(text)
    if args.report_json is not None:
        args.report_json.parent.mkdir(parents=True, exist_ok=True)
        args.report_json.write_text(text + "\n")

    if args.strict_gate and "gate" in report and not report["gate"]["all_passed"]:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
