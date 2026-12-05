void main(){
  int k = 1;
  while (k <= 5) {
  print(k);
  k++;
  }

  for (int i = 1; i <= 5; i++) {
  print(i);
  }

  int j = 1;
  do {
  print(j);
  j++;
  } while (j <= 5);

  List<String> buah = ['apel', 'pisang', 'jeruk'];
  for (var b in buah) {
  print(b);
  }

  int umur = 20;

  if (umur >= 18) {
  print('Sudah dewasa');
  } else if (umur >= 13) {
  print('Remaja');
  } else {
  print('Anak-anak');
  }
}
