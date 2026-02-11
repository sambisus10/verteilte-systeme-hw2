import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'api_service.dart';
import 'card_widget.dart';

/// Tab for comparing two players' hands given shared community cards.
class CompareTab extends StatefulWidget {
  const CompareTab({super.key});

  @override
  State<CompareTab> createState() => _CompareTabState();
}

class _CompareTabState extends State<CompareTab> {
  final ApiService _api = ApiService();
  final List<TextEditingController> _communityControllers =
      List.generate(5, (_) => TextEditingController());
  final List<TextEditingController> _p1Controllers =
      List.generate(2, (_) => TextEditingController());
  final List<TextEditingController> _p2Controllers =
      List.generate(2, (_) => TextEditingController());

  CompareResult? _result;
  bool _isLoading = false;
  String? _error;

  @override
  void dispose() {
    for (final c in _communityControllers) {
      c.dispose();
    }
    for (final c in _p1Controllers) {
      c.dispose();
    }
    for (final c in _p2Controllers) {
      c.dispose();
    }
    super.dispose();
  }

  List<String> _getCardValues(List<TextEditingController> controllers) {
    return controllers.map((c) => c.text.trim().toUpperCase()).toList();
  }

  Future<void> _compare() async {
    setState(() {
      _isLoading = true;
      _error = null;
      _result = null;
    });

    try {
      final result = await _api.compare(
        _getCardValues(_communityControllers),
        _getCardValues(_p1Controllers),
        _getCardValues(_p2Controllers),
      );
      setState(() {
        _result = result;
        _isLoading = false;
      });
    } catch (e) {
      setState(() {
        _error = e.toString().replaceFirst('Exception: ', '');
        _isLoading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 600),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Community Cards
              Text(
                'Community Cards',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 16,
                  fontWeight: FontWeight.w600,
                  color: Colors.white,
                ),
              ),
              const SizedBox(height: 8),
              Wrap(
                spacing: 12,
                runSpacing: 12,
                children: [
                  for (int i = 0; i < 5; i++)
                    CardInput(controller: _communityControllers[i]),
                ],
              ),
              const SizedBox(height: 24),

              // Player 1
              Text(
                'Player 1 Hole Cards',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 16,
                  fontWeight: FontWeight.w600,
                  color: Colors.amber,
                ),
              ),
              const SizedBox(height: 8),
              Row(
                children: [
                  CardInput(controller: _p1Controllers[0]),
                  const SizedBox(width: 12),
                  CardInput(controller: _p1Controllers[1]),
                ],
              ),
              const SizedBox(height: 16),

              // Player 2
              Text(
                'Player 2 Hole Cards',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 16,
                  fontWeight: FontWeight.w600,
                  color: Colors.cyanAccent,
                ),
              ),
              const SizedBox(height: 8),
              Row(
                children: [
                  CardInput(controller: _p2Controllers[0]),
                  const SizedBox(width: 12),
                  CardInput(controller: _p2Controllers[1]),
                ],
              ),
              const SizedBox(height: 8),
              Text(
                'Card format: Suit (H/D/S/C) + Rank (2-9/T/J/Q/K/A)',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 12,
                  color: Colors.white38,
                ),
              ),
              const SizedBox(height: 24),

              // Compare Button
              ElevatedButton(
                onPressed: _isLoading ? null : _compare,
                style: ElevatedButton.styleFrom(
                  backgroundColor: const Color(0xFF2E7D32),
                  foregroundColor: Colors.white,
                  padding: const EdgeInsets.symmetric(vertical: 16),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                ),
                child: _isLoading
                    ? const SizedBox(
                        height: 24,
                        width: 24,
                        child: CircularProgressIndicator(
                          strokeWidth: 2.5,
                          color: Colors.white,
                        ),
                      )
                    : Text(
                        'COMPARE HANDS',
                        style: GoogleFonts.spaceGrotesk(
                          fontSize: 16,
                          fontWeight: FontWeight.bold,
                          letterSpacing: 1.5,
                        ),
                      ),
              ),
              const SizedBox(height: 24),

              // Result
              if (_error != null)
                _buildErrorBox(_error!)
              else if (_result != null)
                _buildResultCard(_result!),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildResultCard(CompareResult result) {
    final String winnerText;
    final Color winnerColor;
    switch (result.result) {
      case 'player1':
        winnerText = 'Player 1 Wins!';
        winnerColor = Colors.amber;
        break;
      case 'player2':
        winnerText = 'Player 2 Wins!';
        winnerColor = Colors.cyanAccent;
        break;
      default:
        winnerText = 'Tie!';
        winnerColor = Colors.white;
    }

    return Container(
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        gradient: const LinearGradient(
          colors: [Color(0xFF1B5E20), Color(0xFF2E7D32)],
        ),
        borderRadius: BorderRadius.circular(16),
      ),
      child: Column(
        children: [
          // Winner announcement
          Text(
            winnerText,
            style: GoogleFonts.spaceGrotesk(
              fontSize: 28,
              fontWeight: FontWeight.bold,
              color: winnerColor,
            ),
          ),
          const SizedBox(height: 20),

          // Player 1 result
          _buildPlayerResult(
            'Player 1',
            result.player1,
            Colors.amber,
            result.result == 'player1',
          ),
          const SizedBox(height: 16),

          // Player 2 result
          _buildPlayerResult(
            'Player 2',
            result.player2,
            Colors.cyanAccent,
            result.result == 'player2',
          ),
        ],
      ),
    );
  }

  Widget _buildPlayerResult(
      String label, PlayerResult player, Color color, bool isWinner) {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: isWinner
            ? Colors.white.withOpacity(0.15)
            : Colors.white.withOpacity(0.05),
        borderRadius: BorderRadius.circular(12),
        border: isWinner ? Border.all(color: color, width: 2) : null,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                label,
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                  color: color,
                ),
              ),
              const Spacer(),
              Text(
                player.handRank,
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 16,
                  fontWeight: FontWeight.bold,
                  color: Colors.white,
                ),
              ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children:
                player.bestHand.map((c) => PokerCardWidget(cardCode: c)).toList(),
          ),
        ],
      ),
    );
  }

  Widget _buildErrorBox(String error) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: Colors.red.withOpacity(0.15),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: Colors.red.shade300),
      ),
      child: Row(
        children: [
          Icon(Icons.error_outline, color: Colors.red.shade300),
          const SizedBox(width: 12),
          Expanded(
            child: Text(
              error,
              style: GoogleFonts.spaceGrotesk(
                color: Colors.red.shade200,
                fontWeight: FontWeight.w500,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
