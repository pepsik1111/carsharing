class Ride {
  final int id;
  final String carModel;
  final String date;
  final String cost;
  final int duration;

  Ride({
    required this.id,
    required this.carModel,
    required this.date,
    required this.cost,
    required this.duration,
  });

  factory Ride.fromJson(Map<String, dynamic> json) {
    return Ride(
      id: json['order_id'] ?? 0,
      carModel: json['car'] ?? 'Unknown',
      date: json['date'] ?? '',
      cost: json['cost'] ?? '0 RUB',
      duration: json['duration'] ?? 0,
    );
  }
}
