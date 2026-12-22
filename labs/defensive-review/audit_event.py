"""Synthetic source for static review; no service or data files are needed."""


def audit_event(case_number, private_note):
    fields = {"case": case_number, "category": "training"}
    fields["detail"] = private_note
    return fields
