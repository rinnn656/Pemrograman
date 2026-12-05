int hitung(int x, int y, int Function(int, int) operasi) {
  return operasi(x, y);
}

void main() {
  var hasil = hitung(4, 5, (a, b) => a * b);
  print(hasil); // Output: 20
}
