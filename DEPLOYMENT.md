# Plivo PubSub - Render Deployment Guide

This guide helps you deploy the Plivo PubSub system to [Render](https://render.com).

## Quick Start

1. **Fork the Repository**
   ```bash
   # Fork https://github.com/kbimal53/plivo-pubsub to your GitHub account
   ```

2. **Deploy to Render**
   - Go to [Render Dashboard](https://dashboard.render.com)
   - Click "New" → "Web Service"
   - Connect your GitHub repository
   - Render will automatically detect `render.yaml` and configure everything

3. **Configure Environment Variables (Optional)**
   - Set `API_KEY` to your production API key
   - Leave empty for no authentication

## Manual Configuration

If you prefer manual setup:

### Build Settings
- **Environment**: Go
- **Build Command**: `go build -o build/pubsub-server cmd/server/main.go`
- **Start Command**: `./build/pubsub-server -api-key $API_KEY`

### Environment Variables
- `API_KEY`: Your production API key (optional)
- `PORT`: Automatically set by Render

### Health Check
- **Health Check Path**: `/health`

## Testing Your Deployment

Once deployed, your service will be available at:
```
https://your-service-name.onrender.com
```

Test the health endpoint:
```bash
curl https://your-service-name.onrender.com/health
```

Test WebSocket connection:
```javascript
// In browser console
const ws = new WebSocket('wss://your-service-name.onrender.com/ws');
ws.onopen = () => console.log('Connected!');
ws.onmessage = (e) => console.log('Message:', e.data);
```

## API Usage

With authentication enabled:
```bash
# Create a topic
curl -X POST https://your-service-name.onrender.com/topics \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{"name": "notifications"}'

# List topics
curl https://your-service-name.onrender.com/topics \
  -H "X-API-Key: your-api-key"
```

## Security Notes

1. **Always set a strong API key in production**
2. **Use HTTPS in production** (Render provides this automatically)
3. **Consider rate limiting** for production workloads
4. **Monitor the `/health` and `/stats` endpoints**

## Troubleshooting

### Common Issues

1. **Build Fails**
   - Check Go version compatibility in `go.mod`
   - Ensure all dependencies are available

2. **Server Won't Start**
   - Check logs in Render dashboard
   - Verify environment variables are set correctly

3. **WebSocket Connection Fails**
   - Ensure you're using `wss://` (not `ws://`) for HTTPS domains
   - Check CORS headers if connecting from a web browser

### Logs

Access logs through the Render dashboard or use:
```bash
# If running locally for testing
make logs
```

## Production Recommendations

1. **Use environment-specific API keys**
2. **Set up monitoring and alerting**
3. **Configure backup strategies if needed**
4. **Consider using a load balancer for high availability**
5. **Implement proper logging and metrics collection**

## Support

- **GitHub Issues**: [Report bugs or request features](https://github.com/kbimal53/plivo-pubsub/issues)
- **Documentation**: See the main [README.md](./README.md) for detailed API documentation
