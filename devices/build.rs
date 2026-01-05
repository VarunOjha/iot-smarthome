fn main() {
    tonic_build::configure()
        .compile(&["../proto/iot.proto"], &["../proto"])
        .unwrap();
}
