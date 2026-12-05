void main() {
  Map<String, int> ages = {
    'Arini': 53,
    'Salsa': 41,
    'Cabila': 42,
  };

  var person = {
    'name': 'Arini',
    'age': 53,
    'isStudent': false,
  };
  
  ages['Arini'] = 53;
  ages['Salsa'] = 41;
  ages.remove('Cabila');

  print(ages);
  print(person);
}
