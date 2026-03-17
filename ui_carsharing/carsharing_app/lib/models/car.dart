class Car {
  final int id;
  final String model;
  final bool
  isAvailable; // В Go это поле может называться "free" или "is_available"
  final double lat;
  final double lng;

  Car({
    required this.id,
    required this.model,
    required this.isAvailable,
    required this.lat,
    required this.lng,
  });

  // Фабрика: превращает JSON (Map) в объект Car
  factory Car.fromJson(Map<String, dynamic> json) {
    return Car(
      id: json['id'],
      model: json['model'],
      // Проверяем ключи, так как в разных версиях твоего API были разные названия
      isAvailable: json['free'] ?? json['is_available'] ?? false,
      // Приводим к double, так как иногда API может вернуть int
      lat: (json['lat'] as num).toDouble(),
      lng: (json['lng'] as num).toDouble(),
    );
  }
}
