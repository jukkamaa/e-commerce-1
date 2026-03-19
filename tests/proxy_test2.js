const http = require('http');

const options = {
  hostname: 'localhost',
  port: 3000,
  path: '/api/v1/me',
  method: 'GET',
  headers: {
    'Authorization': 'Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzM5MjA5NDksImlhdCI6MTc3MzkxOTE0OSwicm9sZSI6InVzZXIiLCJzdWIiOiIzZTVmY2M0MC0wYzgzLTQ5MjgtODJlZS04NGFjNDNlZjY2OTYifQ.-8PQ3xFd0eCyqWC2_bcgZfv9craZCut8jA5OAKcCbx8'
  }
};

const req = http.request(options, (res) => {
  console.log(`STATUS: ${res.statusCode}`);
  res.on('data', (chunk) => {
    console.log(`BODY: ${chunk}`);
  });
});

req.end();
