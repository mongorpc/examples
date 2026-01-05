
import { MongoRPCClient } from '@mongorpc/client';
import * as readline from 'readline';

const client = new MongoRPCClient({
    address: 'localhost:50051',
});

const db = client.db('example_db');
const todos = db.collection('todos');

const rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout,
    prompt: 'node-cli> ',
});

console.log('🚀 MongoRPC Node CLI');
console.log('Commands: list, add <text>, toggle <id>, exit');

rl.prompt();

rl.on('line', async (line: string) => {
    const [cmd, ...args] = line.trim().split(' ');
    const text = args.join(' ');

    try {
        switch (cmd) {
            case 'list':
                const list = await todos.find({});
                if (list.length === 0) console.log('No todos found.');
                list.forEach((t: any) => {
                    const status = t.completed ? '[x]' : '[ ]';
                    console.log(`${status} ${t.text} (ID: ${t._id})`);
                });
                break;

            case 'add':
                if (!text) {
                    console.log('Usage: add <text>');
                    break;
                }
                const res = await todos.insertOne({
                    text,
                    completed: false,
                    createdAt: Date.now(),
                });
                console.log(`Todo added with ID: ${res.insertedId}`);
                break;

            case 'toggle':
                if (!args[0]) {
                    console.log('Usage: toggle <id>');
                    break;
                }
                // fetch first to check status
                const id = args[0];
                const doc = await todos.findOne({ _id: id });
                if (!doc) {
                    console.log('Todo not found');
                    break;
                }
                await todos.updateOne(
                    { _id: id },
                    { $set: { completed: !doc.completed } }
                );
                console.log('Todo toggled.');
                break;

            case 'exit':
                rl.close();
                process.exit(0);
                break;

            default:
                console.log(`Unknown command: ${cmd}`);
                break;
        }
    } catch (err) {
        console.error('Error:', err);
    }
    rl.prompt();
});
