use poseidon::poseidon2::Poseidon2;
use std::embedded_curve_ops::EmbeddedCurvePoint;
pub global N_OPERATORS: u32 = 5;
pub global THRESHOLD: u32 = 3;

pub fn operator_set_commitment(
    operator_set_id: u32,
    operators: [EmbeddedCurvePoint; N_OPERATORS],
) -> Field {
    let mut inputs: [Field; 11] = [0; 11];
    inputs[0] = operator_set_id as Field;
    for i in 0..N_OPERATORS {
        inputs[1 + 2 * i] = operators[i].x;
        inputs[2 + 2 * i] = operators[i].y;
    }
    Poseidon2::hash(inputs, 11)
}

