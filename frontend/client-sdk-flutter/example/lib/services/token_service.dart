import 'dart:convert';
import 'package:http/http.dart' as http;

/// Service for fetching LiveKit access tokens from the backend
class TokenService {
  final String backendUrl;

  TokenService({required this.backendUrl});

  /// Request a token from the backend
  /// 
  /// [room] - the room name to join
  /// [identity] - the participant identity/name
  /// [metadata] - optional metadata for the participant
  Future<String> requestToken({
    required String room,
    required String identity,
    String? metadata,
  }) async {
    try {
      final url = Uri.parse('$backendUrl/api/token');
      
      print('Token Service: Requesting token from $url');
      print('  Room: $room');
      print('  Identity: $identity');
      
      final response = await http.post(
        url,
        headers: {
          'Content-Type': 'application/json',
        },
        body: jsonEncode({
          'room': room,
          'identity': identity,
          if (metadata != null) 'metadata': metadata,
        }),
      ).timeout(
        const Duration(seconds: 10),
        onTimeout: () {
          print('Token Service: Request timed out after 10 seconds');
          throw Exception('Token request timeout');
        },
      );

      print('Token Service: Response status code: ${response.statusCode}');
      
      if (response.statusCode == 200) {
        final json = jsonDecode(response.body) as Map<String, dynamic>;
        final token = json['token'] as String?;
        
        if (token == null || token.isEmpty) {
          print('Token Service: ERROR - Token is null or empty');
          throw Exception('Invalid token in response');
        }
        
        print('Token Service: SUCCESS - Token received (${token.length} chars)');
        return token;
      } else {
        final errorBody = response.body;
        print('Token Service: ERROR - Status ${response.statusCode}');
        print('Token Service: ERROR - Body: $errorBody');
        throw Exception('Failed to get token: ${response.statusCode} - $errorBody');
      }
    } catch (e) {
      print('Token Service: EXCEPTION - $e');
      rethrow;
    }
  }
}
