import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

/// A widget that displays a poker card with its suit symbol and rank.
class PokerCardWidget extends StatelessWidget {
  final String cardCode; // e.g., "HA" for Heart Ace

  const PokerCardWidget({super.key, required this.cardCode});

  static const _suitSymbols = {
    'H': '\u2665', // ♥
    'D': '\u2666', // ♦
    'S': '\u2660', // ♠
    'C': '\u2663', // ♣
  };

  static const _suitColors = {
    'H': Colors.red,
    'D': Colors.red,
    'S': Colors.black,
    'C': Colors.black,
  };

  static const _rankDisplay = {
    'A': 'A',
    '2': '2',
    '3': '3',
    '4': '4',
    '5': '5',
    '6': '6',
    '7': '7',
    '8': '8',
    '9': '9',
    'T': '10',
    'J': 'J',
    'Q': 'Q',
    'K': 'K',
  };

  @override
  Widget build(BuildContext context) {
    if (cardCode.length != 2) return const SizedBox();

    final suit = cardCode[0];
    final rank = cardCode[1];
    final color = _suitColors[suit] ?? Colors.black;
    final symbol = _suitSymbols[suit] ?? '?';
    final display = _rankDisplay[rank] ?? rank;

    return Container(
      width: 56,
      height: 80,
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: Colors.grey.shade300),
        boxShadow: [
          BoxShadow(
            color: Colors.black.withOpacity(0.1),
            blurRadius: 4,
            offset: const Offset(1, 2),
          ),
        ],
      ),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Text(
            display,
            style: GoogleFonts.robotoMono(
              fontSize: 20,
              fontWeight: FontWeight.bold,
              color: color,
            ),
          ),
          Text(
            symbol,
            style: TextStyle(
              fontSize: 18,
              color: color,
            ),
          ),
        ],
      ),
    );
  }
}

/// A row of poker card widgets.
class CardRow extends StatelessWidget {
  final List<String> cards;
  final String label;

  const CardRow({super.key, required this.cards, required this.label});

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 8),
          child: Text(
            label,
            style: GoogleFonts.spaceGrotesk(
              fontSize: 13,
              fontWeight: FontWeight.w600,
              color: Colors.white70,
            ),
          ),
        ),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: cards.map((c) => PokerCardWidget(cardCode: c)).toList(),
        ),
      ],
    );
  }
}

/// Input widget for entering card codes.
class CardInput extends StatelessWidget {
  final TextEditingController controller;
  final String hint;
  final double width;

  const CardInput({
    super.key,
    required this.controller,
    this.hint = 'e.g. HA',
    this.width = 70,
  });

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: width,
      child: TextField(
        controller: controller,
        textAlign: TextAlign.center,
        textCapitalization: TextCapitalization.characters,
        maxLength: 2,
        style: GoogleFonts.robotoMono(
          fontSize: 16,
          fontWeight: FontWeight.w600,
          color: Colors.white,
        ),
        decoration: InputDecoration(
          hintText: hint,
          hintStyle: GoogleFonts.robotoMono(
            fontSize: 12,
            color: Colors.white30,
          ),
          counterText: '',
          filled: true,
          fillColor: Colors.white.withOpacity(0.1),
          border: OutlineInputBorder(
            borderRadius: BorderRadius.circular(8),
            borderSide: BorderSide.none,
          ),
          focusedBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(8),
            borderSide: const BorderSide(color: Colors.greenAccent, width: 2),
          ),
          contentPadding:
              const EdgeInsets.symmetric(horizontal: 8, vertical: 12),
        ),
      ),
    );
  }
}
