import 'dart:convert';
import 'package:http/http.dart' as http;

/// Data model for a hand evaluation result.
class EvaluateResult {
  final List<String> bestHand;
  final String handRank;

  EvaluateResult({required this.bestHand, required this.handRank});

  factory EvaluateResult.fromJson(Map<String, dynamic> json) {
    return EvaluateResult(
      bestHand: List<String>.from(json['bestHand']),
      handRank: json['handRank'] as String,
    );
  }
}

/// Data model for a player's hand result in a comparison.
class PlayerResult {
  final List<String> bestHand;
  final String handRank;

  PlayerResult({required this.bestHand, required this.handRank});

  factory PlayerResult.fromJson(Map<String, dynamic> json) {
    return PlayerResult(
      bestHand: List<String>.from(json['bestHand']),
      handRank: json['handRank'] as String,
    );
  }
}

/// Data model for a hand comparison result.
class CompareResult {
  final PlayerResult player1;
  final PlayerResult player2;
  final String result; // "player1", "player2", or "tie"

  CompareResult({
    required this.player1,
    required this.player2,
    required this.result,
  });

  factory CompareResult.fromJson(Map<String, dynamic> json) {
    return CompareResult(
      player1: PlayerResult.fromJson(json['player1']),
      player2: PlayerResult.fromJson(json['player2']),
      result: json['result'] as String,
    );
  }
}

/// Data model for a Monte Carlo simulation result.
class SimulateResult {
  final double winProbability;
  final double tieProbability;
  final double loseProbability;
  final int numSimulations;

  SimulateResult({
    required this.winProbability,
    required this.tieProbability,
    required this.loseProbability,
    required this.numSimulations,
  });

  factory SimulateResult.fromJson(Map<String, dynamic> json) {
    return SimulateResult(
      winProbability: (json['winProbability'] as num).toDouble(),
      tieProbability: (json['tieProbability'] as num).toDouble(),
      loseProbability: (json['loseProbability'] as num).toDouble(),
      numSimulations: json['numSimulations'] as int,
    );
  }
}

/// REST API client for the poker hand evaluator backend.
class ApiService {
  /// Backend URL - configurable via compile-time environment variable.
  /// Defaults to empty string (relative URL) for production (nginx proxy).
  static const String _backendUrl = String.fromEnvironment(
    'BACKEND_URL',
    defaultValue: '',
  );

  /// Evaluates the best 5-card hand from 2 hole cards and 5 community cards.
  Future<EvaluateResult> evaluate(
    List<String> holeCards,
    List<String> communityCards,
  ) async {
    final response = await http.post(
      Uri.parse('$_backendUrl/api/evaluate'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'holeCards': holeCards,
        'communityCards': communityCards,
      }),
    );

    if (response.statusCode != 200) {
      final error = jsonDecode(response.body);
      throw Exception(error['error'] ?? 'Unknown error');
    }

    return EvaluateResult.fromJson(jsonDecode(response.body));
  }

  /// Compares the best hands of two players given shared community cards.
  Future<CompareResult> compare(
    List<String> communityCards,
    List<String> player1HoleCards,
    List<String> player2HoleCards,
  ) async {
    final response = await http.post(
      Uri.parse('$_backendUrl/api/compare'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'communityCards': communityCards,
        'player1HoleCards': player1HoleCards,
        'player2HoleCards': player2HoleCards,
      }),
    );

    if (response.statusCode != 200) {
      final error = jsonDecode(response.body);
      throw Exception(error['error'] ?? 'Unknown error');
    }

    return CompareResult.fromJson(jsonDecode(response.body));
  }

  /// Runs a Monte Carlo simulation to estimate winning probability.
  Future<SimulateResult> simulate(
    List<String> holeCards,
    List<String> communityCards,
    int numPlayers,
    int numSimulations,
  ) async {
    final response = await http.post(
      Uri.parse('$_backendUrl/api/simulate'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'holeCards': holeCards,
        'communityCards': communityCards,
        'numPlayers': numPlayers,
        'numSimulations': numSimulations,
      }),
    );

    if (response.statusCode != 200) {
      final error = jsonDecode(response.body);
      throw Exception(error['error'] ?? 'Unknown error');
    }

    return SimulateResult.fromJson(jsonDecode(response.body));
  }
}
