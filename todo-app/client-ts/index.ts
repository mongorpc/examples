import { MongoRPCClient } from 'mongorpc';

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

interface Task {
    _id?: string;
    title: string;
    status: string;
    teamId: string;
    assigneeId: string;
    createdAt: number;
    [key: string]: unknown;
}

async function main() {
    console.log("👤 Client B (Bob - Engineering) connecting...");

    const client = new MongoRPCClient({
        address: '127.0.0.1:50059',
    });

    const db = client.db('todo_app');
    const tasks = db.collection<Task>('tasks');

    console.log("👀 Bob watching tasks for Engineering team...");

    // Watch loop
    const stream = tasks.onQuerySnapshot({ teamId: 'Engineering' });

    for await (const snapshot of stream) {
        console.log(`📦 Bob received snapshot: ${snapshot.documents.length} tasks`);

        for (const doc of snapshot.documents) {
            console.log(`   - ${doc._id}: ${doc.title} [${doc.status}]`);

            // If we see the task Alice created in "Todo" status, update it
            if (doc.title === "Fix Login Bug" && doc.status === "Todo") {
                console.log("🛠️  Bob picking up task: 'Fix Login Bug' -> 'In Progress'");

                // Simulate working time
                await sleep(500);

                await tasks.updateMany(
                    { _id: doc._id }, // Filter
                    { $set: { status: "In Progress" } } // Update
                );

                console.log("✅ Bob updated task status");
            }
        }
    }
}

main().catch(console.error);
