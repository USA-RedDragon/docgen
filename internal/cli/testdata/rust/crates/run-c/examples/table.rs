fn main() {
    println!("| Name | Greeting |");
    println!("|------|----------|");
    for name in ["Ada", "Grace"] {
        println!("| {} | {} |", name, run_c::greeting(name));
    }
}
