# Full Solution

Please notice that there are also other ways to solve this challenge correctly!

### TL;DR:

1. Analyze traffic that is being sent to the preinstalled API Gateway by adding a `/{+proxy}` route to a Lambda function that logs the full request.
2. Setup the Lambda function to check health, write updates and read state.
3. Setup Access-Logs on the API Gateway.
