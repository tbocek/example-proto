use rasn::{der};
use rasn::prelude::*; 
use rasn_derive::{AsnType, Decode, Encode};

#[derive(Debug, Clone, AsnType, Encode, Decode)]
pub struct TestASN {
    pub code: i64,
    pub message: String,
}

fn main() {
    // Build a TestASN struct
    let original = TestASN {
        code: 77,
        message: "Anybody there?".to_string(),
    };

    // Encode to DER
    let der_bytes = der::encode(&original).expect("DER encode failed");
    println!("DER bytes: {:02x?}", der_bytes);

    // Decode from DER
    let decoded: TestASN = der::decode(&der_bytes).expect("DER decode failed");
    println!("Decoded struct: {:?}", decoded);
}
