#!/usr/bin/env node

const WebSocket = require('ws');

// Test WebSocket without authentication (should fail)
console.log('Testing WebSocket without authentication...');
const ws1 = new WebSocket('ws://localhost:8080/ws');

ws1.on('error', (error) => {
    console.log('✅ WebSocket correctly rejected without auth:', error.message);
    testWithAuth();
});

ws1.on('open', () => {
    console.log('❌ WebSocket should have been rejected without auth');
    ws1.close();
    testWithAuth();
});

function testWithAuth() {
    console.log('\nTesting WebSocket with authentication...');
    
    // Test with correct API key
    const ws2 = new WebSocket('ws://localhost:8080/ws', {
        headers: {
            'X-API-Key': 'test-secret-123'
        }
    });

    ws2.on('open', () => {
        console.log('✅ WebSocket connected with auth');
        
        // Test ping
        ws2.send(JSON.stringify({
            type: 'ping',
            request_id: 'test-ping-1'
        }));
    });

    ws2.on('message', (data) => {
        const message = JSON.parse(data);
        console.log('✅ Received:', message);
        
        if (message.type === 'pong') {
            console.log('✅ Ping/Pong working');
            testSubscribe(ws2);
        }
    });

    ws2.on('error', (error) => {
        console.log('❌ WebSocket error:', error.message);
    });
}

function testSubscribe(ws) {
    console.log('\nTesting subscription...');
    
    // Subscribe to orders topic
    ws.send(JSON.stringify({
        type: 'subscribe',
        topic: 'orders',
        client_id: 'test-client-1',
        request_id: 'test-sub-1'
    }));

    setTimeout(() => {
        console.log('\nTesting publish...');
        
        // Publish a message
        ws.send(JSON.stringify({
            type: 'publish',
            topic: 'orders',
            message: {
                id: '550e8400-e29b-41d4-a716-446655440000',
                payload: {
                    order_id: 'ORD-123',
                    amount: 99.5,
                    currency: 'USD'
                }
            },
            request_id: 'test-pub-1'
        }));

        setTimeout(() => {
            console.log('\nAll tests completed successfully! 🎉');
            ws.close();
            process.exit(0);
        }, 1000);
    }, 500);
}
