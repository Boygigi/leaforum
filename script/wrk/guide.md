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
4. `feed.lua` - Tests feed retrieval performance with authentication and random pagination
5. `feed_rebuild.lua` - Tests feed rebuild functionality with authentication
6. `feed_multi_user.lua` - Tests feed retrieval with multiple concurrent users

## Automated Testing

For convenience, an automated test script is provided to run a sequence of feed tests with appropriate parameters:

```bash
# Run with default host (localhost:8080)
./run_feed_tests.sh

# Or specify a custom host
./run_feed_tests.sh api.yourdomain.com
```

The script will:
1. Run a sequence of feed tests with appropriate parameters
2. Save results to timestamped directories
3. Generate a summary report with key metrics
4. Allow time for system recovery between tests

This is the recommended way to run comprehensive feed performance tests.

## Running Individual Tests

If you prefer to run tests individually, you can use the following commands:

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

### Feed Test

This test simulates the feed retrieval workflow including authentication and random pagination:

```bash
wrk -t4 -c50 -d30s -s script/wrk/feed.lua http://localhost:8080
```

Note: Before running this test, ensure that a user with email "updated@example.com" and password "NewPassword123" exists in your database, and this user has feed items (follows users, has articles, etc.).

### Feed Rebuild Test

This test simulates the feed rebuild functionality with authentication and random since_days parameter:

```bash
wrk -t2 -c20 -d30s -s script/wrk/feed_rebuild.lua http://localhost:8080
```

Note: 
- Ensure that a user with email "updated@example.com" and password "NewPassword123" exists in your database.
- This test uses fewer connections as the rebuild operation is resource-intensive and typically not performed concurrently at high volumes.

### Multi-User Feed Test

This test simulates multiple different users concurrently accessing their feeds:

```bash
wrk -t8 -c100 -d60s -s script/wrk/feed_multi_user.lua http://localhost:8080
```

Note:
- Before running this test, ensure that the users defined in the script (user1@example.com through user5@example.com with password "Password123") exist in your database.
- This test is ideal for simulating real-world scenarios where multiple different users access the system simultaneously.
- Monitor Redis usage closely during this test as it puts the most pressure on the caching system.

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
6. For feed testing, ensure you have sufficient data in the system to simulate realistic load

## Feed System Testing Strategy

When testing the feed system, consider the following scenarios:

1. **Normal load test**: Use moderate connections and duration to establish a baseline
2. **Peak load test**: Simulate high traffic with increased connections
3. **Endurance test**: Run a longer test (5-10 minutes) to detect memory leaks or degradation
4. **Concurrent users test**: Simulate different users accessing feeds simultaneously by adjusting token handling

### Monitoring Feed Performance

During feed testing, monitor these aspects:

1. **Redis performance**: Watch for high memory usage and command latency
2. **Database load**: Monitor query execution times, especially for large feed rebuilds
3. **Application memory**: Check for memory leaks during extended feed operations
4. **Network I/O**: Measure throughput between application and data stores

### Feed Testing Checklist

Before running feed tests at scale:

- [ ] Ensure sufficient test data (articles, users, interactions)
- [ ] Verify Redis configuration and capacity
- [ ] Set up monitoring dashboards for key metrics
- [ ] Have a rollback plan if system performance degrades
- [ ] Test both read and write operations on the feed system

## Recommended Test Sequence

For a complete evaluation of the feed system's performance, run the following sequence of tests:

1. **Basic feed test** with `feed.lua` and modest parameters (30s duration, 50 connections)
2. **Multi-user test** with `feed_multi_user.lua` to evaluate cache effectiveness
3. **Endurance test** with `feed.lua` but longer duration (5+ minutes)
4. **Rebuild test** with `feed_rebuild.lua` to evaluate background processing
5. **Combined load test** - run feed retrieval and rebuild tests simultaneously to simulate real-world load

After each test, allow the system to stabilize before proceeding to the next test.

## Interpreting Feed Test Results

The key metrics to focus on during feed testing:

1. **Request latency**: Feed operations should ideally complete in under 100ms for a good user experience
2. **Requests/sec**: Measure the maximum throughput your system can handle
3. **Error rates**: Monitor the percentage of failed requests, especially under high load
4. **Cache hit rate**: If Redis monitoring is available, track cache effectiveness
5. **Memory usage growth**: Watch for memory leaks during extended testing

## Optimizing Feed Performance

If test results indicate performance issues, consider these optimization strategies:

1. Increase Redis cache capacity and optimize cache policies
2. Implement pagination more aggressively on feed endpoints
3. Add database indexes for common feed-related queries
4. Consider denormalizing some data to reduce join complexity
5. For large-scale deployments, implement feed fanout limits for users with many followers
6. Use background workers for CPU-intensive feed operations
