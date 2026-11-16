from typing import Dict, Any 

def determine_triage(scores: Dict[str, float]) -> str:
    acl = scores.get("acl_tear", 0.0)
    pcl = scores.get("pcl_tear", 0.0)
    meniscus = max(scores.get("medial_menicius_tear", 0.0), scores.get("lateral_meniscus_tear", 0.0))

    if acl >= 0.70 or pcl >= 0.70:
        return "Merah"
    elif meniscus >= 0.60 or scores.get("osteoartritis", 0.0) >= 0.65:
        return "Kuning"
    return "Hijau"

def generate_draft_report(scores: Dict[str, float], triage: str) -> str:
    findings = []
    if scores.get("acl_tear", 0.0) >= 0.50:
        findings.append(f"")
    if scores.get("joint_effusion", 0.0) >= 0.50:
        findings.append(f"")
    if not findings:
        findings.append()

    report = f"""=== DRAFT LAPORAN ANALISIS MRI LUTUT ===
    Kategori Triase: {triage}
    
    TEMUAN UTAMA: 
    {chr(10).join(findings)}

    SARAN TINDAKAN KLINIS:
    - Kategori {triage} : Rekomendasi verifikasi segera oleh Dokter Spesialis Ortopedi / Bedah Muskuloskeletal.
"""
    return report