import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'api_service.dart';
import 'card_widget.dart';

/// Tab for running Monte Carlo simulations to estimate winning probability.
class SimulateTab extends StatefulWidget {
  const SimulateTab({super.key});

  @override
  State<SimulateTab> createState() => _SimulateTabState();
}

class _SimulateTabState extends State<SimulateTab> {
  final ApiService _api = ApiService();
  final List<TextEditingController> _holeControllers =
      List.generate(2, (_) => TextEditingController());
  final List<TextEditingController> _communityControllers =
      List.generate(5, (_) => TextEditingController());
  final TextEditingController _simulationsController =
      TextEditingController(text: '10000');

  int _numPlayers = 2;
  int _numCommunityCards = 0; // 0 = pre-flop, 3 = flop, 4 = turn, 5 = river
  SimulateResult? _result;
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
    _simulationsController.dispose();
    super.dispose();
  }

  List<String> _getCardValues(List<TextEditingController> controllers, int count) {
    return controllers.take(count).map((c) => c.text.trim().toUpperCase()).toList();
  }

  Future<void> _simulate() async {
    final simCount = int.tryParse(_simulationsController.text.trim());
    if (simCount == null || simCount < 1) {
      setState(() {
        _error = 'Please enter a valid number of simulations';
      });
      return;
    }

    setState(() {
      _isLoading = true;
      _error = null;
      _result = null;
    });

    try {
      final result = await _api.simulate(
        _getCardValues(_holeControllers, 2),
        _getCardValues(_communityControllers, _numCommunityCards),
        _numPlayers,
        simCount,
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

  String _communityLabel(int count) {
    switch (count) {
      case 0:
        return 'Pre-Flop (0 cards)';
      case 3:
        return 'Flop (3 cards)';
      case 4:
        return 'Turn (4 cards)';
      case 5:
        return 'River (5 cards)';
      default:
        return '$count cards';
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
                  CardInput(controller: _holeControllers[0]),
                  const SizedBox(width: 12),
                  CardInput(controller: _holeControllers[1]),
                ],
              ),
              const SizedBox(height: 24),

              // Community Cards Stage
              Text(
                'Community Cards Stage',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 16,
                  fontWeight: FontWeight.w600,
                  color: Colors.white,
                ),
              ),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                children: [0, 3, 4, 5].map((count) {
                  return ChoiceChip(
                    label: Text(_communityLabel(count)),
                    selected: _numCommunityCards == count,
                    onSelected: (selected) {
                      if (selected) {
                        setState(() {
                          _numCommunityCards = count;
                        });
                      }
                    },
                    selectedColor: const Color(0xFF2E7D32),
                    labelStyle: GoogleFonts.spaceGrotesk(
                      color: _numCommunityCards == count
                          ? Colors.white
                          : Colors.white70,
                      fontWeight: FontWeight.w500,
                    ),
                    backgroundColor: Colors.white.withOpacity(0.1),
                    side: BorderSide.none,
                  );
                }).toList(),
              ),
              const SizedBox(height: 12),

              // Community card inputs (shown based on selection)
              if (_numCommunityCards > 0) ...[
                Wrap(
                  spacing: 12,
                  runSpacing: 12,
                  children: [
                    for (int i = 0; i < _numCommunityCards; i++)
                      CardInput(controller: _communityControllers[i]),
                  ],
                ),
                const SizedBox(height: 16),
              ],

              // Number of Players
              Text(
                'Number of Players: $_numPlayers',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 16,
                  fontWeight: FontWeight.w600,
                  color: Colors.white,
                ),
              ),
              Slider(
                value: _numPlayers.toDouble(),
                min: 2,
                max: 10,
                divisions: 8,
                label: '$_numPlayers',
                activeColor: const Color(0xFF2E7D32),
                onChanged: (value) {
                  setState(() {
                    _numPlayers = value.round();
                  });
                },
              ),
              const SizedBox(height: 16),

              // Number of Simulations
              Text(
                'Number of Simulations',
                style: GoogleFonts.spaceGrotesk(
                  fontSize: 16,
                  fontWeight: FontWeight.w600,
                  color: Colors.white,
                ),
              ),
              const SizedBox(height: 8),
              SizedBox(
                width: 200,
                child: TextField(
                  controller: _simulationsController,
                  keyboardType: TextInputType.number,
                  style: GoogleFonts.robotoMono(
                    fontSize: 16,
                    color: Colors.white,
                  ),
                  decoration: InputDecoration(
                    filled: true,
                    fillColor: Colors.white.withOpacity(0.1),
                    border: OutlineInputBorder(
                      borderRadius: BorderRadius.circular(8),
                      borderSide: BorderSide.none,
                    ),
                    focusedBorder: OutlineInputBorder(
                      borderRadius: BorderRadius.circular(8),
                      borderSide:
                          const BorderSide(color: Colors.greenAccent, width: 2),
                    ),
                    contentPadding:
                        const EdgeInsets.symmetric(horizontal: 12, vertical: 12),
                  ),
                ),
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

              // Simulate Button
              ElevatedButton(
                onPressed: _isLoading ? null : _simulate,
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
                        'RUN SIMULATION',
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

  Widget _buildResultCard(SimulateResult result) {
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
            'Simulation Results',
            style: GoogleFonts.spaceGrotesk(
              fontSize: 20,
              fontWeight: FontWeight.bold,
              color: Colors.white,
            ),
          ),
          Text(
            '${result.numSimulations} simulations',
            style: GoogleFonts.spaceGrotesk(
              fontSize: 13,
              color: Colors.white54,
            ),
          ),
          const SizedBox(height: 20),
          _buildProbabilityBar(
            'Win',
            result.winProbability,
            Colors.greenAccent,
          ),
          const SizedBox(height: 12),
          _buildProbabilityBar(
            'Tie',
            result.tieProbability,
            Colors.amberAccent,
          ),
          const SizedBox(height: 12),
          _buildProbabilityBar(
            'Lose',
            result.loseProbability,
            Colors.redAccent,
          ),
        ],
      ),
    );
  }

  Widget _buildProbabilityBar(String label, double probability, Color color) {
    final percentage = (probability * 100).toStringAsFixed(1);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(
              label,
              style: GoogleFonts.spaceGrotesk(
                fontSize: 14,
                fontWeight: FontWeight.w600,
                color: color,
              ),
            ),
            Text(
              '$percentage%',
              style: GoogleFonts.robotoMono(
                fontSize: 16,
                fontWeight: FontWeight.bold,
                color: Colors.white,
              ),
            ),
          ],
        ),
        const SizedBox(height: 4),
        ClipRRect(
          borderRadius: BorderRadius.circular(4),
          child: LinearProgressIndicator(
            value: probability,
            minHeight: 8,
            backgroundColor: Colors.white.withOpacity(0.1),
            valueColor: AlwaysStoppedAnimation<Color>(color),
          ),
        ),
      ],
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
