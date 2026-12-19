// MongoRPC quickstart in Dart: insert a document and list the latest ones.
//
//   export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)
//   dart run
import 'dart:io';

import 'package:mongorpc_dart/mongorpc_dart.dart';

Future<void> main() async {
  final token = Platform.environment['MONGORPC_TOKEN'];
  if (token == null || token.isEmpty) {
    stderr.writeln('Set MONGORPC_TOKEN, for example: '
        r'export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)');
    exit(1);
  }

  final client = MongoRPC(
    Platform.environment['MONGORPC_ADDRESS'] ?? 'localhost:50051',
    token: token,
  );
  final visitors = client.database('examples').collection('visitors');

  try {
    final id = await visitors.insertOne({
      'name': 'Dart',
      'platform': Platform.operatingSystem,
      'visitedAt': DateTime.now().toUtc(), // a BSON date (server 2.0.1+)
    });
    print('Added visitor $id');

    final latest = await visitors.find({}, limit: 5, sort: {'visitedAt': -1});
    print('Latest visitors:');
    for (final v in latest) {
      print('  ${v['visitedAt']}  ${v['name']} on ${v['platform']}');
    }
  } finally {
    await client.close();
  }
}
