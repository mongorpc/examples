// Creates the examples.analytics collection and its indexes with the admin
// client. Admin credentials bypass security rules: use them only in
// back-office scripts and servers, never in apps.
//
//   npm start
import { MongoRPCAdminClient } from '@mongorpc/client';

const admin = new MongoRPCAdminClient({
    address: process.env.MONGORPC_ADDRESS ?? 'localhost:50051',
    adminKey: process.env.MONGORPC_ADMIN_KEY ?? 'dev-admin-key',
    adminSecret: process.env.MONGORPC_ADMIN_SECRET ?? 'dev-admin-secret',
});
const db = admin.db('examples');

try {
    await db.dropCollection('analytics');
    console.log('Dropped analytics.');
} catch {
    console.log('analytics did not exist.');
}

await db.createCollection('analytics');
const analytics = db.collection('analytics');
await analytics.createIndex({ timestamp: -1 });
await analytics.createIndex({ userId: 1, sessionId: 1 }, { unique: true });
console.log('Created analytics with indexes on timestamp and unique (userId, sessionId).');
