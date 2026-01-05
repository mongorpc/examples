
import { MongoRPCAdminClient } from '@mongorpc/client';

async function main() {
    console.log('🔑 Administrator Script Starting...');
    const client = new MongoRPCAdminClient({
        address: 'localhost:50051',
        adminKey: {
            key: 'secret',
            secret: 'secret',
        },
    });

    // AdminClient -> Database (db method)
    const db = client.db('example_db');

    try {
        // 1. Drop Collection
        console.log('🗑️  Dropping "analytics" collection...');
        try {
            await db.dropCollection('analytics');
            console.log('   Dropped.');
        } catch (e: any) {
            console.log('   Stats: Collection likely did not exist.');
        }

        // 2. Create Collection
        console.log('✨ Creating "analytics" collection...');
        await db.createCollection('analytics');
        console.log('   Created.');

        // 3. Create Indexes
        console.log('⚡ Creating Indexes...');
        const col = db.collection('analytics');

        await col.createIndex({ timestamp: -1 });
        console.log('   Index on timestamp created.');

        await col.createIndex(
            { userId: 1, sessionId: 1 },
            { unique: true }
        );
        console.log('   Unique Compound Index created.');

        console.log('✅ Admin tasks completed successfully.');
    } catch (err) {
        console.error('❌ Error:', err);
    } finally {
        // client.close() might not exist on AdminClient if not implemented?
        // Checking admin.ts source: class MongoRPCAdminClient ... no close() method in snippet Step 4114?
        // Snippet shows constructor, getHeaders, db, get grpcClient. NO close().
        // So we skip close or rely on process exit.
        // However, Node process might hang if grpc channel open.
        // But `client.client` (PromiseClient) doesn't expose close directly usually unless transport does.
        // We will just exit process.
        process.exit(0);
    }
}

main();
