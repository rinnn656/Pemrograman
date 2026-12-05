Stream<int> countNumbers(int max) async* {
  for (int i = 1; i <= max; i++) {
    await Future.delayed(Duration(seconds: 1));
    yield i; // Mengirim nilai ke stream
  }
}
void main() async {
  await for (int number in countNumbers(3)) {
    print("Angka: $number");
  }
}
