// A feed update is unique, but reading the current certificate is permissionless.
pub fn is_update(round: u64, digest: Field, current: u64, current_digest: Field) -> bool {
    assert(round > 0);
    assert(round >= current, "VDI older round");
    if round == current {
        assert(digest == current_digest, "VDI conflicting header");
    }
    round > current
}

#[test]
fn reuse_or_advance() {
    assert(is_update(1, 55, 0, 0));
    assert(!is_update(1, 55, 1, 55));
    assert(is_update(2, 56, 1, 55));
}

#[test(should_fail)]
fn reject_conflict() {
    let _ = is_update(1, 56, 1, 55);
}

#[test(should_fail)]
fn reject_rollback() {
    let _ = is_update(1, 55, 2, 56);
}
