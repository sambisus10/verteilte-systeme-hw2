import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'evaluate_tab.dart';
import 'compare_tab.dart';
import 'simulate_tab.dart';

void main() {
  runApp(const PokerApp());
}

/// Main application widget for the Texas Hold'em Poker Hand Evaluator.
class PokerApp extends StatelessWidget {
  const PokerApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: "Texas Hold'em Poker",
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        useMaterial3: true,
        colorScheme: ColorScheme.fromSeed(
          seedColor: const Color(0xFF1B5E20),
          brightness: Brightness.dark,
        ),
        textTheme: GoogleFonts.spaceGroteskTextTheme(
          ThemeData.dark().textTheme,
        ),
      ),
      home: const PokerHomeScreen(),
    );
  }
}

/// Home screen with tabbed navigation for Evaluate, Compare, and Simulate.
class PokerHomeScreen extends StatelessWidget {
  const PokerHomeScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return DefaultTabController(
      length: 3,
      child: Scaffold(
        body: Container(
          decoration: const BoxDecoration(
            gradient: LinearGradient(
              begin: Alignment.topCenter,
              end: Alignment.bottomCenter,
              colors: [
                Color(0xFF0A3D0A), // Dark green (poker table)
                Color(0xFF0D1B0D), // Very dark green
                Color(0xFF0A0F0A), // Near black
              ],
            ),
          ),
          child: SafeArea(
            child: Column(
              children: [
                // Header
                Padding(
                  padding: const EdgeInsets.fromLTRB(24, 16, 24, 0),
                  child: Row(
                    children: [
                      Container(
                        padding: const EdgeInsets.all(10),
                        decoration: BoxDecoration(
                          color: Colors.white.withOpacity(0.1),
                          borderRadius: BorderRadius.circular(12),
                        ),
                        child: const Text(
                          '\u2660\u2665',
                          style: TextStyle(fontSize: 24),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              "Texas Hold'em",
                              style: GoogleFonts.spaceGrotesk(
                                fontSize: 24,
                                fontWeight: FontWeight.bold,
                                color: Colors.white,
                                letterSpacing: -0.5,
                              ),
                            ),
                            Text(
                              'Hand Evaluator & Probability Calculator',
                              style: GoogleFonts.spaceGrotesk(
                                fontSize: 13,
                                color: Colors.white54,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 16),

                // Tab Bar
                TabBar(
                  indicatorColor: const Color(0xFF4CAF50),
                  indicatorWeight: 3,
                  labelColor: Colors.white,
                  unselectedLabelColor: Colors.white54,
                  labelStyle: GoogleFonts.spaceGrotesk(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                  ),
                  tabs: const [
                    Tab(icon: Icon(Icons.style), text: 'Evaluate'),
                    Tab(icon: Icon(Icons.compare_arrows), text: 'Compare'),
                    Tab(icon: Icon(Icons.casino), text: 'Simulate'),
                  ],
                ),

                // Tab Views
                const Expanded(
                  child: TabBarView(
                    children: [
                      EvaluateTab(),
                      CompareTab(),
                      SimulateTab(),
                    ],
                  ),
                ),

                // Footer
                Padding(
                  padding: const EdgeInsets.all(12),
                  child: Text(
                    'Powered by Go REST API on GKE',
                    style: GoogleFonts.spaceGrotesk(
                      color: Colors.white24,
                      fontSize: 11,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
