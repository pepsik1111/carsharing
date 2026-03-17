import 'dart:async'; // Для таймера
import 'package:flutter/material.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart';
import '../services/api_service.dart';
import '../models/car.dart';
import 'profile_screen.dart';

class MapScreen extends StatefulWidget {
  const MapScreen({super.key});

  @override
  State<MapScreen> createState() => _MapScreenState();
}

class _MapScreenState extends State<MapScreen> {
  final ApiService _apiService = ApiService();

  // Состояние
  List<Car> _cars = [];
  bool _isLoading = true;

  // Данные текущей поездки
  Car? _activeCar; // Какая машина арендована
  Timer? _timer; // Объект таймера
  int _secondsElapsed = 0; // Сколько секунд длится поездка

  @override
  void initState() {
    super.initState();
    _loadData();
  }

  // Загрузка машин
  Future<void> _loadData() async {
    setState(() => _isLoading = true);
    final cars = await _apiService.getCars();
    setState(() {
      _cars = cars;
      _isLoading = false;
    });
  }

  // --- ЛОГИКА АРЕНДЫ ---
  Future<void> _rentCar(Car car) async {
    // 1. Закрываем нижнее меню (BottomSheet)
    Navigator.pop(context);

    // 2. Отправляем запрос
    final error = await _apiService.rentCar(car.id);

    if (error == null) {
      // 3. Успех! Запускаем "Режим поездки"
      setState(() {
        _activeCar = car;
        _secondsElapsed = 0;
      });
      _startTimer();

      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text("Вы арендовали ${car.model}!")));
    } else {
      // Ошибка
      _showError(error);
      _loadData(); // Обновим карту, вдруг машину уже забрали
    }
  }

  // --- ЛОГИКА ЗАВЕРШЕНИЯ ---
  Future<void> _finishRent() async {
    if (_activeCar == null) return;

    final result = await _apiService.stopRent(_activeCar!.id);

    if (result != null) {
      // Успех! Останавливаем всё
      _stopTimer();

      // Показываем чек (Dialog)
      _showReceiptDialog(result['cost'], result['minutes']);

      setState(() {
        _activeCar = null; // Выходим из режима поездки
      });

      // Обновляем карту (чтобы машина снова стала свободной)
      _loadData();
    } else {
      _showError("Не удалось завершить аренду. Попробуйте снова.");
    }
  }

  // Таймер (просто для красоты интерфейса)
  void _startTimer() {
    _timer = Timer.periodic(const Duration(seconds: 1), (timer) {
      setState(() {
        _secondsElapsed++;
      });
    });
  }

  void _stopTimer() {
    _timer?.cancel();
  }

  // --- ИНТЕРФЕЙС ---
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Carsharing Go'),
        backgroundColor: Colors.blueAccent,
        actions: [
          IconButton(onPressed: _loadData, icon: const Icon(Icons.refresh)),
        ],
      ),

      // ДОБАВЛЯЕМ БОКОВОЕ МЕНЮ
      drawer: Drawer(
        child: ListView(
          padding: EdgeInsets.zero,
          children: [
            const DrawerHeader(
              decoration: BoxDecoration(color: Colors.blueAccent),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Icon(Icons.directions_car, size: 60, color: Colors.white),
                  SizedBox(height: 10),
                  Text(
                    "Carsharing Go",
                    style: TextStyle(color: Colors.white, fontSize: 24),
                  ),
                ],
              ),
            ),
            ListTile(
              leading: const Icon(Icons.person),
              title: const Text('Личный кабинет'),
              onTap: () {
                // Закрываем меню
                Navigator.pop(context);
                // Переходим в профиль
                Navigator.push(
                  context,
                  MaterialPageRoute(
                    builder: (context) => const ProfileScreen(),
                  ), // Не забудь импортировать файл!
                );
              },
            ),
            ListTile(
              leading: const Icon(Icons.settings),
              title: const Text('Настройки'),
              onTap: () {}, // Заготовка на будущее
            ),
          ],
        ),
      ),
      body: Stack(
        children: [
          // 1. КАРТА
          FlutterMap(
            options: const MapOptions(
              initialCenter: LatLng(45.03547, 38.97531), // Краснодар
              initialZoom: 13.0,
            ),
            children: [
              TileLayer(
                urlTemplate: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
                userAgentPackageName: 'com.example.carsharing_app',
              ),
              // Рисуем маркеры ТОЛЬКО если нет активной аренды
              if (_activeCar == null)
                MarkerLayer(
                  markers: _cars.map((car) {
                    return Marker(
                      point: LatLng(car.lat, car.lng),
                      width: 50,
                      height: 50,
                      child: GestureDetector(
                        onTap: () => _showRentSheet(car),
                        child: Icon(
                          Icons.directions_car_filled,
                          // Если машина занята (isAvailable == false) - красим в серый
                          color: car.isAvailable ? Colors.green : Colors.grey,
                          size: 40,
                        ),
                      ),
                    );
                  }).toList(),
                ),
            ],
          ),

          // 2. ПАНЕЛЬ АКТИВНОЙ ПОЕЗДКИ (Появляется, если _activeCar != null)
          if (_activeCar != null)
            Positioned(
              bottom: 0,
              left: 0,
              right: 0,
              child: Container(
                padding: const EdgeInsets.all(24),
                decoration: const BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
                  boxShadow: [BoxShadow(blurRadius: 10, color: Colors.black26)],
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      "Вы за рулем ${_activeCar!.model}",
                      style: const TextStyle(
                        fontSize: 18,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                    const SizedBox(height: 10),
                    Text(
                      _formatTime(_secondsElapsed),
                      style: const TextStyle(
                        fontSize: 48,
                        fontWeight: FontWeight.w300,
                        color: Colors.blueAccent,
                      ),
                    ),
                    const SizedBox(height: 10),
                    const Text("Тариф: 10 руб/мин"),
                    const SizedBox(height: 20),
                    SizedBox(
                      width: double.infinity,
                      height: 50,
                      child: ElevatedButton(
                        onPressed: _finishRent,
                        style: ElevatedButton.styleFrom(
                          backgroundColor: Colors.red,
                        ),
                        child: const Text(
                          "ЗАВЕРШИТЬ ПОЕЗДКУ",
                          style: TextStyle(color: Colors.white),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),

          // Индикатор загрузки
          if (_isLoading) const Center(child: CircularProgressIndicator()),
        ],
      ),
    );
  }

  // Меню перед арендой
  void _showRentSheet(Car car) {
    showModalBottomSheet(
      context: context,
      builder: (ctx) {
        return Container(
          height: 200,
          padding: const EdgeInsets.all(20),
          child: Column(
            children: [
              Text(
                car.model,
                style: const TextStyle(
                  fontSize: 24,
                  fontWeight: FontWeight.bold,
                ),
              ),
              const SizedBox(height: 10),
              Text(
                car.isAvailable ? "Свободна" : "УЖЕ ЗАНЯТА",
                style: TextStyle(
                  color: car.isAvailable ? Colors.green : Colors.red,
                ),
              ),
              const SizedBox(height: 20),
              SizedBox(
                width: double.infinity,
                child: ElevatedButton(
                  // Если машина занята - блокируем кнопку
                  onPressed: car.isAvailable ? () => _rentCar(car) : null,
                  style: ElevatedButton.styleFrom(
                    backgroundColor: Colors.green,
                    foregroundColor: Colors.white,
                  ),
                  child: const Text("ПОЕХАЛИ!"),
                ),
              ),
            ],
          ),
        );
      },
    );
  }

  // Диалог с чеком
  void _showReceiptDialog(dynamic cost, dynamic minutes) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text("Поездка завершена"),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text("Время: $minutes мин"),
            const SizedBox(height: 10),
            Text(
              "Итого: $cost",
              style: const TextStyle(
                fontSize: 24,
                fontWeight: FontWeight.bold,
                color: Colors.green,
              ),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text("ОК"),
          ),
        ],
      ),
    );
  }

  void _showError(String message) {
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(message), backgroundColor: Colors.red),
    );
  }

  // Форматирование секунд в MM:SS
  String _formatTime(int seconds) {
    final m = (seconds / 60).floor().toString().padLeft(2, '0');
    final s = (seconds % 60).toString().padLeft(2, '0');
    return "$m:$s";
  }
}
