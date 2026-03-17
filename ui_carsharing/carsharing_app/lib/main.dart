import 'package:carsharing_app/services/theme_provider.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'screens/login_screen.dart'; // Импортируем экран логина

void main() {
  runApp(
    ChangeNotifierProvider(
      create: (_) => ThemeProvider(),
      child: const MyApp(),
    ),
  );
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Carsharing Go',
      theme: ThemeData(primarySwatch: Colors.blue, useMaterial3: true),
      // Ставим LoginScreen первым экраном
      home: const LoginScreen(),
    );
  }
}
