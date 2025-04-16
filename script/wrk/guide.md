# Performance Testing with wrk

This guide explains how to use the wrk HTTP benchmarking tool to test the performance of the Leaforum API endpoints.

## Prerequisites

- [wrk](https://github.com/wg/wrk) must be installed on your system
- Leaforum server must be running on localhost:8080 (or update the endpoint URLs accordingly)

## Available Test Scripts

The following Lua scripts are available for performance testing:

1. `signup.lua` - Tests user registration performance with random email generation
2. `login.lua` - Tests user login performance with fixed credentials
3. `profile.lua` - Tests authentication and profile retrieval flow

## Running the Tests

### User Registration Test

This test will generate unique email addresses for each request to test registration performance:

```bash
wrk -t4 -c100 -d30s -s script/wrk/signup.lua http://localhost:8080/users/register
```

Parameters:
- `-t4`: Uses 4 threads
- `-c100`: Simulates 100 concurrent connections
- `-d30s`: Runs the test for 30 seconds
- `-s script/wrk/signup.lua`: Uses the signup script
- `http://localhost:8080/users/register`: Target endpoint

### User Login Test

This test repeatedly logs in with the same credentials to test authentication performance:

```bash
wrk -t4 -c100 -d30s -s script/wrk/login.lua http://localhost:8080/users/login
```

Note: Before running this test, ensure that a user with email "12347@test.com" and password "hello@world2025" exists in your database.

### User Profile Test

This more complex test first logs in to obtain a JWT token, then uses that token to access the protected profile endpoint:

```bash
wrk -t4 -c50 -d30s -s script/wrk/profile.lua http://localhost:8080
```

Note: Before running this test, ensure that a user with email "123@test.com" and password "Hello@#$world2025" exists in your database.

## Understanding Results

wrk provides several metrics in its output:

- **Latency**: Distribution of response times
- **Requests/sec**: Number of requests per second (throughput)
- **Transfer/sec**: Network throughput
- **HTTP errors**: Count of non-200 responses

Example output:
```
Running 30s test @ http://localhost:8080/users/login
  4 threads and 100 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency    34.92ms    6.83ms  89.56ms   67.43%
    Req/Sec     720.12    130.01     1.12k    76.09%
  86165 requests in 30.09s, 14.88MB read
Requests/sec:   2863.71
Transfer/sec:    506.28KB
```

## Tips for Effective Testing

1. Start with a low number of connections and gradually increase
2. Run tests multiple times to account for variability
3. Monitor server resource usage during tests (CPU, memory, disk I/O)
4. For realistic tests, use different test parameters to simulate various load scenarios
5. Test during off-peak hours to minimize interference from other processes
