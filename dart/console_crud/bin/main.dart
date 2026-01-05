import 'dart:io';
import 'package:mongorpc_dart/mongorpc_dart.dart';

void main(List<String> arguments) async {
  print('🚀 MongoRPC Dart Console App');

  // Connect - single address string
  final client = MongoRPC('localhost:50051');
  final db = client.database('example_db');
  final col = db.collection('visitors');

  try {
    // 1. Insert
    print('✨ Adding visitor...');
    final id = await col.insertOne({
      'name': 'Dart Bot',
      'timestamp': DateTime.now().toIso8601String(),
      'platform': Platform.operatingSystem,
    });
    // insertOne returns Future<String> directly
    print('   Visitor added with ID: $id');

    // 2. List
    print('📋 Recent Visitors:');
    final visitors = await col.find(
      {}, // filter is positional
      limit: 5,
      sort: {'timestamp': -1},
    );

    if (visitors.isEmpty) {
      print('   No visitors found.');
    } else {
      for (var v in visitors) {
        print('   - [${v['timestamp']}] ${v['name']} (${v['_id']})');
      }
    }
  } catch (e) {
    print('❌ Error: $e');
  } finally {
    await client.close();
  }
}
