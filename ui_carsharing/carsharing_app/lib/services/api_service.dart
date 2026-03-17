import 'package:dio/dio.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import '../models/car.dart';

class ApiService {
  // Для эмулятора Android: 10.0.2.2
  // Для реального устройства: твой локальный IP (например 192.168.1.X)
  static const String baseUrl = 'http://10.0.2.2:8080';

  final Dio _dio = Dio(BaseOptions(baseUrl: baseUrl));
  // Создаем хранилище для секретных данных
  final _storage = const FlutterSecureStorage();

  // --- ЛОГИН ---
  // Обновленный метод LOGIN: сохраняем email
  Future<String?> login(String email, String password) async {
    try {
      final response = await _dio.post(
        '/login',
        data: {'email': email, 'password': password},
      );

      final token = response.data['token'];
      await _storage.write(key: 'jwt_token', value: token);
      // СОХРАНЯЕМ EMAIL, чтобы показать его в профиле
      await _storage.write(key: 'user_email', value: email);

      return null;
    } catch (e) {
      // ... (обработка ошибок как была)
      return "Ошибка входа";
    }
  }

  // Новый метод: ПОЛУЧЕНИЕ ИСТОРИИ
  // Возвращает список динамических объектов (JSON)
  Future<List<dynamic>> getHistory() async {
    try {
      final token = await _storage.read(key: 'jwt_token');
      final response = await _dio.get(
        '/history', // Эндпоинт, который мы создали в сервисе orders
        options: Options(headers: {'Authorization': 'Bearer $token'}),
      );
      return response.data;
    } catch (e) {
      print("Ошибка загрузки истории: $e");
      return [];
    }
  }

  // Новый метод: ПОЛУЧЕНИЕ EMAIL
  Future<String?> getUserEmail() async {
    return await _storage.read(key: 'user_email');
  }

  // --- ПОЛУЧЕНИЕ СПИСКА МАШИН (с токеном) ---
  Future<List<Car>> getCars() async {
    try {
      // Достаем токен перед запросом
      final token = await _storage.read(key: 'jwt_token');

      // Добавляем заголовок авторизации, если токен есть
      // (Хотя для GET /cars он пока необязателен в твоем Gateway, но пригодится)
      final options = token != null
          ? Options(headers: {'Authorization': 'Bearer $token'})
          : null;

      final response = await _dio.get('/cars', options: options);

      List<dynamic> data = response.data;
      return data.map((json) => Car.fromJson(json)).toList();
    } catch (e) {
      print("Ошибка при загрузке машин: $e");
      return [];
    }
  }

  // --- АРЕНДА (Rent) ---
  Future<String?> rentCar(int carId) async {
    try {
      final token = await _storage.read(key: 'jwt_token');
      // POST запрос с заголовком Authorization
      await _dio.post(
        '/rent',
        data: {'car_id': carId},
        options: Options(headers: {'Authorization': 'Bearer $token'}),
      );
      return null; // Ошибок нет
    } catch (e) {
      if (e is DioException) {
        // Если сервер вернул 409 (Conflict), значит машина занята
        if (e.response?.statusCode == 409) {
          return "Машина уже занята кем-то другим!";
        }
        return "Ошибка сервера: ${e.response?.statusCode}";
      }
      return "Не удалось арендовать: $e";
    }
  }

  // --- ЗАВЕРШЕНИЕ (Stop Rent) ---
  // Возвращает Map с чеком (стоимость, время) или null, если ошибка
  Future<Map<String, dynamic>?> stopRent(int carId) async {
    try {
      final token = await _storage.read(key: 'jwt_token');
      final response = await _dio.post(
        '/stop_rent',
        data: {'car_id': carId},
        options: Options(headers: {'Authorization': 'Bearer $token'}),
      );
      return response.data; // Возвращаем JSON с чеком (cost, minutes)
    } catch (e) {
      print("Ошибка завершения аренды: $e");
      return null;
    }
  }

  // --- РЕГИСТРАЦИЯ ---
  Future<String?> register(String email, String password) async {
    try {
      await _dio.post(
        '/register',
        data: {'email': email, 'password': password},
      );
      return null; // null = Успех (ошибок нет)
    } catch (e) {
      if (e is DioException) {
        if (e.response?.statusCode == 500) {
          return "Пользователь с таким email уже существует!";
        }
        return "Ошибка сервера: ${e.response?.statusCode}";
      }
      return "Ошибка регистрации: $e";
    }
  }

  // Метод выхода (удаляем токен)
  Future<void> logout() async {
    await _storage.delete(key: 'jwt_token');
  }
}
