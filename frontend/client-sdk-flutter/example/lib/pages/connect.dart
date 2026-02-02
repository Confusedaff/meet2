import 'package:flutter/material.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:livekit_client/livekit_client.dart';
import 'package:livekit_example/pages/prejoin.dart';
import 'package:livekit_example/widgets/text_field.dart';
import 'package:livekit_example/services/token_service.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:permission_handler/permission_handler.dart';

import 'dart:async';
import '../exts.dart';

class ConnectPage extends StatefulWidget {
  //
  const ConnectPage({
    super.key,
  });

  @override
  State<StatefulWidget> createState() => _ConnectPageState();
}

class _ConnectPageState extends State<ConnectPage> {
  //
  static const _storeKeyUri = 'wss://meet1-6th3itw2.livekit.cloud';
  static const _storeKeyToken = 'https://cloud-api.livekit.io/api/sandbox/connection-details';
  static const _storeKeyBackendUrl = 'backend_url';
  static const _storeKeyRoomName = 'room_name';
  static const _storeKeyIdentity = 'identity';
  static const _storeKeyAutoToken = 'auto_token';
  static const _storeKeySimulcast = 'simulcast';
  static const _storeKeyAdaptiveStream = 'adaptive-stream';
  static const _storeKeyDynacast = 'dynacast';
  static const _storeKeyE2EE = 'e2ee';
  static const _storeKeySharedKey = 'rJZbfe3MqgR3q218nef233mcmXC8mGGEzZ1dMmc9AUtC';
  static const _storeKeyMultiCodec = 'multi-codec';
  static const _storeKeyPreferredCodec = 'preferred-codec';

  final _uriCtrl = TextEditingController();
  final _tokenCtrl = TextEditingController();
  final _sharedKeyCtrl = TextEditingController();
  final _backendUrlCtrl = TextEditingController();
  final _roomNameCtrl = TextEditingController();
  final _identityCtrl = TextEditingController();
  
  late TokenService _tokenService;
  
  bool _simulcast = true;
  bool _adaptiveStream = true;
  bool _dynacast = true;
  bool _busy = false;
  bool _e2ee = false;
  bool _multiCodec = false;
  bool _autoToken = false;
  String _preferredCodec = 'VP8';

  @override
  void initState() {
    super.initState();
    // Set default backend URL based on platform
    String defaultBackendUrl = 'http://127.0.0.1:8080';
    if (lkPlatformIs(PlatformType.android)) {
      defaultBackendUrl = 'http://10.0.2.2:8080'; // Android emulator uses 10.0.2.2 to reach host
    }
    _tokenService = TokenService(backendUrl: defaultBackendUrl);
    unawaited(_readPrefs());
    if (lkPlatformIs(PlatformType.android)) {
      unawaited(_checkPermissions());
    }
  }

  @override
  void dispose() {
    _uriCtrl.dispose();
    _tokenCtrl.dispose();
    _backendUrlCtrl.dispose();
    _roomNameCtrl.dispose();
    _identityCtrl.dispose();
    super.dispose();
  }

  Future<void> _checkPermissions() async {
    var status = await Permission.bluetooth.request();
    if (status.isPermanentlyDenied) {
      print('Bluetooth Permission disabled');
    }

    status = await Permission.bluetoothConnect.request();
    if (status.isPermanentlyDenied) {
      print('Bluetooth Connect Permission disabled');
    }

    status = await Permission.camera.request();
    if (status.isPermanentlyDenied) {
      print('Camera Permission disabled');
    }

    status = await Permission.microphone.request();
    if (status.isPermanentlyDenied) {
      print('Microphone Permission disabled');
    }
  }

  // Read saved URL and Token
   Future<void> _readPrefs() async {
     final prefs = await SharedPreferences.getInstance();
     
     // Determine default backend URL based on platform
     String defaultBackendUrl = 'http://127.0.0.1:8080';
     if (lkPlatformIs(PlatformType.android)) {
       defaultBackendUrl = 'http://10.0.2.2:8080'; // Android emulator
     }
     
// Get and fix LiveKit Server URL
      String savedServerUrl = prefs.getString(_storeKeyUri) ?? 'ws://127.0.0.1:7880';
      // Fix: If saved URL uses http:// or localhost or port 7881, correct it to proper WebSocket URL
      if (savedServerUrl.contains('ws://127.0.0.1:7881')) {
        print('Detected old/incorrect LiveKit Server URL, switching to ws://127.0.0.1:7880');
        savedServerUrl = 'ws://127.0.0.1:7880';
      }
     _uriCtrl.text =
         const bool.hasEnvironment('URL') ? const String.fromEnvironment('URL') : savedServerUrl;
     
     _tokenCtrl.text = const bool.hasEnvironment('TOKEN')
         ? const String.fromEnvironment('TOKEN')
         : prefs.getString(_storeKeyToken) ?? '';
     
     // Get backend URL from preferences or use default
     // Fix: If saved URL is on port 7880 (old LiveKit API port), use new token service port 8080
     String savedBackendUrl = prefs.getString(_storeKeyBackendUrl) ?? defaultBackendUrl;
     if (savedBackendUrl.contains(':7880')) {
       print('Detected old backend URL on port 7880, switching to port 8080 (token service)');
       savedBackendUrl = savedBackendUrl.replaceAll(':7880', ':8080');
     }
     
     _backendUrlCtrl.text = const bool.hasEnvironment('BACKEND_URL')
         ? const String.fromEnvironment('BACKEND_URL')
         : savedBackendUrl;
    _roomNameCtrl.text = const bool.hasEnvironment('ROOM')
        ? const String.fromEnvironment('ROOM')
        : prefs.getString(_storeKeyRoomName) ?? 'demo-room';
    _identityCtrl.text = const bool.hasEnvironment('IDENTITY')
        ? const String.fromEnvironment('IDENTITY')
        : prefs.getString(_storeKeyIdentity) ?? 'participant-${DateTime.now().millisecondsSinceEpoch}';
    _sharedKeyCtrl.text = const bool.hasEnvironment('E2EEKEY')
        ? const String.fromEnvironment('E2EEKEY')
        : prefs.getString(_storeKeySharedKey) ?? '';
    setState(() {
      _simulcast = prefs.getBool(_storeKeySimulcast) ?? true;
      _adaptiveStream = prefs.getBool(_storeKeyAdaptiveStream) ?? true;
      _dynacast = prefs.getBool(_storeKeyDynacast) ?? true;
      _e2ee = prefs.getBool(_storeKeyE2EE) ?? false;
      _multiCodec = prefs.getBool(_storeKeyMultiCodec) ?? false;
      _autoToken = prefs.getBool(_storeKeyAutoToken) ?? false;
      _preferredCodec = prefs.getString(_storeKeyPreferredCodec) ?? 'VP8';
      // Update token service with backend URL from preferences
      _tokenService = TokenService(backendUrl: _backendUrlCtrl.text);
    });
  }

  // Save URL and Token
  Future<void> _writePrefs() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_storeKeyUri, _uriCtrl.text);
    await prefs.setString(_storeKeyToken, _tokenCtrl.text);
    await prefs.setString(_storeKeyBackendUrl, _backendUrlCtrl.text);
    await prefs.setString(_storeKeyRoomName, _roomNameCtrl.text);
    await prefs.setString(_storeKeyIdentity, _identityCtrl.text);
    await prefs.setString(_storeKeySharedKey, _sharedKeyCtrl.text);
    await prefs.setBool(_storeKeySimulcast, _simulcast);
    await prefs.setBool(_storeKeyAdaptiveStream, _adaptiveStream);
    await prefs.setBool(_storeKeyDynacast, _dynacast);
    await prefs.setBool(_storeKeyE2EE, _e2ee);
    await prefs.setBool(_storeKeyMultiCodec, _multiCodec);
    await prefs.setBool(_storeKeyAutoToken, _autoToken);
    await prefs.setString(_storeKeyPreferredCodec, _preferredCodec);
  }

  Future<void> _connect(BuildContext ctx) async {
    //
    try {
      setState(() {
        _busy = true;
      });

       // Save URL and Token for convenience
       await _writePrefs();
       
       // Update token service with current backend URL
       _tokenService = TokenService(backendUrl: _backendUrlCtrl.text);

       String token = _tokenCtrl.text;
       
       // If auto-token is enabled, clear any cached token and request a fresh one from backend
       if (_autoToken) {
         // Always get a fresh token when auto-token is enabled, even if one is cached
         token = '';
       }
       
       // If auto-token is enabled and no token provided, request token from backend
       if (_autoToken && token.isEmpty) {
        print('Requesting token from backend for room: ${_roomNameCtrl.text}, identity: ${_identityCtrl.text}...');
        try {
          token = await _tokenService.requestToken(
            room: _roomNameCtrl.text,
            identity: _identityCtrl.text,
          );
          // Update the token field with the received token
          _tokenCtrl.text = token;
          await _writePrefs();
          print('Token received successfully');
        } catch (e) {
          if (!ctx.mounted) return;
          await ctx.showErrorDialog(Exception('Failed to get token from backend: $e'));
          return;
        }
      }

      print('Connecting with url: ${_uriCtrl.text}, '
          'token: ${token.isEmpty ? '(empty)' : '***'}, '
          'room: ${_roomNameCtrl.text}...');

      final url = _uriCtrl.text;
      final e2eeKey = _sharedKeyCtrl.text;
      if (!ctx.mounted) return;
      await Navigator.push<void>(
        ctx,
        MaterialPageRoute(
            builder: (_) => PreJoinPage(
                  args: JoinArgs(
                    url: url,
                    token: token,
                    e2ee: _e2ee,
                    e2eeKey: e2eeKey,
                    simulcast: _simulcast,
                    adaptiveStream: _adaptiveStream,
                    dynacast: _dynacast,
                    preferredCodec: _preferredCodec,
                    enableBackupVideoCodec: ['VP9', 'AV1'].contains(_preferredCodec),
                  ),
                )),
      );
    } catch (error) {
      print('Could not connect $error');
      if (!ctx.mounted) return;
      await ctx.showErrorDialog(error);
    } finally {
      setState(() {
        _busy = false;
      });
    }
  }

  void _setSimulcast(bool? value) async {
    if (value == null || _simulcast == value) return;
    setState(() {
      _simulcast = value;
    });
  }

  void _setE2EE(bool? value) async {
    if (value == null || _e2ee == value) return;
    setState(() {
      _e2ee = value;
    });
  }

  void _setAdaptiveStream(bool? value) async {
    if (value == null || _adaptiveStream == value) return;
    setState(() {
      _adaptiveStream = value;
    });
  }

  void _setDynacast(bool? value) async {
    if (value == null || _dynacast == value) return;
    setState(() {
      _dynacast = value;
    });
  }

  void _setMultiCodec(bool? value) async {
    if (value == null || _multiCodec == value) return;
    setState(() {
      _multiCodec = value;
    });
  }

  @override
  Widget build(BuildContext context) => Scaffold(
        body: Container(
          alignment: Alignment.center,
          child: SingleChildScrollView(
            child: Container(
              padding: const EdgeInsets.symmetric(
                horizontal: 20,
                vertical: 20,
              ),
              constraints: const BoxConstraints(maxWidth: 400),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(
                    padding: const EdgeInsets.only(bottom: 70),
                    child: SvgPicture.asset(
                      'images/logo-dark.svg',
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 25),
                    child: LKTextField(
                      label: 'Server URL',
                      ctrl: _uriCtrl,
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 25),
                    child: LKTextField(
                      label: 'Backend URL (for token generation)',
                      ctrl: _backendUrlCtrl,
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 25),
                    child: LKTextField(
                      label: 'Room Name',
                      ctrl: _roomNameCtrl,
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 25),
                    child: LKTextField(
                      label: 'Identity (Participant Name)',
                      ctrl: _identityCtrl,
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 5),
                    child: Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        const Text('Auto-Generate Token'),
                        Switch(
                          value: _autoToken,
                          onChanged: (value) {
                            setState(() {
                              _autoToken = value;
                              if (value) {
                                _tokenCtrl.clear();
                              }
                            });
                          },
                        ),
                      ],
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 25),
                    child: LKTextField(
                      label: 'Token (manual)',
                      ctrl: _tokenCtrl,
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 25),
                    child: LKTextField(
                      label: 'Shared Key',
                      ctrl: _sharedKeyCtrl,
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 5),
                    child: Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        const Text('E2EE'),
                        Switch(
                          value: _e2ee,
                          onChanged: (value) => _setE2EE(value),
                        ),
                      ],
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 5),
                    child: Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        const Text('Simulcast'),
                        Switch(
                          value: _simulcast,
                          onChanged: (value) => _setSimulcast(value),
                        ),
                      ],
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 5),
                    child: Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        const Text('Adaptive Stream'),
                        Switch(
                          value: _adaptiveStream,
                          onChanged: (value) => _setAdaptiveStream(value),
                        ),
                      ],
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 5),
                    child: Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        const Text('Dynacast'),
                        Switch(
                          value: _dynacast,
                          onChanged: (value) => _setDynacast(value),
                        ),
                      ],
                    ),
                  ),
                  Padding(
                    padding: EdgeInsets.only(bottom: _multiCodec ? 5 : 25),
                    child: Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        const Text('Multi Codec'),
                        Switch(
                          value: _multiCodec,
                          onChanged: (value) => _setMultiCodec(value),
                        ),
                      ],
                    ),
                  ),
                  if (_multiCodec)
                    Padding(
                        padding: const EdgeInsets.only(bottom: 5),
                        child: Row(mainAxisAlignment: MainAxisAlignment.spaceBetween, children: [
                          const Text('Preferred Codec:'),
                          DropdownButton<String>(
                            value: _preferredCodec,
                            icon: const Icon(
                              Icons.arrow_drop_down,
                              color: Colors.blue,
                            ),
                            elevation: 16,
                            style: const TextStyle(color: Colors.blue),
                            underline: Container(
                              height: 2,
                              color: Colors.blueAccent,
                            ),
                            onChanged: (String? value) {
                              if (value == null) return;
                              setState(() {
                                _preferredCodec = value;
                              });
                              unawaited(_writePrefs());
                            },
                            items: ['Preferred Codec', 'AV1', 'VP9', 'VP8', 'H264', 'H265']
                                .map<DropdownMenuItem<String>>((String value) {
                              return DropdownMenuItem<String>(
                                value: value,
                                child: Text(value),
                              );
                            }).toList(),
                          )
                        ])),
                  ElevatedButton(
                    onPressed: _busy ? null : () => _connect(context),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        if (_busy)
                          const Padding(
                            padding: EdgeInsets.only(right: 10),
                            child: SizedBox(
                              height: 15,
                              width: 15,
                              child: CircularProgressIndicator(
                                color: Colors.white,
                                strokeWidth: 2,
                              ),
                            ),
                          ),
                        const Text('CONNECT'),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      );
}
