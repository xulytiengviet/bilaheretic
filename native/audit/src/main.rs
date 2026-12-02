// SPDX-License-Identifier: AGPL-3.0-or-later
use std::env;
fn kl(p: &[f64], q: &[f64]) -> Result<f64, &'static str> {
    fn valid(x: &[f64]) -> bool {
        !x.is_empty() && x.iter().all(|v| v.is_finite() && *v >= 0.0 && *v <= 1.0)
            && (x.iter().sum::<f64>() - 1.0).abs() < 1e-9
    }
    if p.len() != q.len() || !valid(p) || !valid(q) { return Err("invalid distributions"); }
    let mut total = 0.0;
    for (&a, &b) in p.iter().zip(q) {
        if a == 0.0 { continue; }
        if b == 0.0 { return Ok(f64::INFINITY); }
        total += a * (a.ln() - b.ln());
    }
    Ok(total.max(0.0))
}
fn trit(v: u8) -> Result<[i8; 3], &'static str> {
    if v > 26 { return Err("expected 0..26"); }
    let mut n = v as i8;
    let mut out = [0; 3];
    for d in out.iter_mut().rev() { *d = n % 3 - 1; n /= 3; }
    Ok(out)
}
fn parse(s: &str) -> Result<Vec<f64>, String> {
    s.split(',').map(|v| v.parse::<f64>().map_err(|_| "invalid number".to_string())).collect()
}
fn run(args: &[String]) -> Result<(), String> {
    match args {
        [cmd, p, q] if cmd == "kl" => println!("KL(nats)={}", kl(&parse(p)?, &parse(q)?)?),
        [cmd, v] if cmd == "trit" => println!("{:?}", trit(v.parse().map_err(|_| "invalid integer")?)?),
        [cmd, v] if cmd == "ring" => {
            let n: u32 = v.parse().map_err(|_| "invalid integer")?;
            if n >= 108 { return Err("expected 0..107".into()); }
            let a = std::f64::consts::TAU * n as f64 / 108.0;
            println!("cos={} sin={} mod4={} mod27={}", a.cos(), a.sin(), n%4, n%27);
        }
        _ => return Err("usage: bila-audit kl P Q | trit N | ring N".into())
    }
    Ok(())
}
fn main() {
    if let Err(e) = run(&env::args().skip(1).collect::<Vec<_>>()) {
        eprintln!("{e}"); std::process::exit(2);
    }
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test] fn identity() { assert_eq!(kl(&[0.2,0.8], &[0.2,0.8]).unwrap(), 0.0); }
    #[test] fn known() { assert!((kl(&[0.5,0.5], &[0.6,0.4]).unwrap()-0.02041099726).abs()<1e-9); }
    #[test] fn zero() { assert!(kl(&[1.,0.], &[0.,1.]).unwrap().is_infinite()); }
    #[test] fn invalid() { assert!(kl(&[f64::NAN], &[1.]).is_err()); assert!(kl(&[0.2], &[1.]).is_err()); }
    #[test] fn all_trits() { for i in 0..27 {let t=trit(i).unwrap();assert_eq!(9*t[0]+3*t[1]+t[2]+13,i as i8);}assert!(trit(27).is_err()); }
}
