import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'api_service.dart';
import 'card_widget.dart';

/// Tab for evaluating the best 5-card hand from 2 hole cards + 5 community cards.
class EvaluateTab extends StatefulWidget {
  const EvaluateTab({super.key});

  @override
  State<EvaluateTab> createState() => _EvaluateTabState();
}

class _EvaluateTabState extends State<EvaluateTab> {
  final ApiService _api = ApiService();
  final List<TextEditingController> _holeControllers =
      List.generate(2, (_) => TextEditingController());
  final List<TextEditingController> _communityControllers =
      List.generate(5, (_) => TextEditingController());

  EvaluateResult? _result;
  bool _isLoading = false;
  String? _error;

  @override
  void dispose() {
    for (final c in _holeControllers) {
      c.dispose();
    }
    for (final c in _communityControllers) {
      c.dispose();
    }
    super.dispose();
  }

  List<String> _getCardValues(List<TextEditingController> controllers) {
    return controllers.map((c) => c.text.trim().toUpperCase()).toList();
  }

  Future<void> _evaluate() async {
    setState(() {
      _isLoading = true;
      _error = null;
      _result = null;
    });

    try {
      final result = await _api.evaluate(
        _getCardValues(_holeControllers),
        _getCardValues(_communityControllers),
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
              // Hole Cards
              Text(
                'Your Hole Cards',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 16,
                  fontWeight: FontWeight.w600,
                  color: Colors.white,
                ),
              ),
              const SizedBox(height: 8),
              Row(
                children: [
                  for (int i = 0; i < 2; i++) ...[
                    if (i > 0) const SizedBox(width: 12),
                    CardInput(controller: _holeControllers[i]),
                  ],
                ],
              ),
              const SizedBox(height: 24),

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
              const SizedBox(height: 8),
              Text(
                'Card format: Suit (H/D/S/C) + Rank (2-9/T/J/Q/K/A). Example: HA = Heart Ace',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 12,
                  color: Colors.white38,
                ),
              ),
              const SizedBox(height: 24),

              // Evaluate Button
              ElevatedButton(
                onPressed: _isLoading ? null : _evaluate,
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
                        'EVALUATE HAND',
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

  Widget _buildResultCard(EvaluateResult result) {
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
          Text(
            result.handRank,
            style: GoogleFonts.spaceGrotesk(
              fontSize: 28,
              fontWeight: FontWeight.bold,
              color: Colors.white,
            ),
          ),
          const SizedBox(height: 16),
          CardRow(cards: result.bestHand, label: 'Best Hand'),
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
