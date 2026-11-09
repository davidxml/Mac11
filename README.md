# Mac11
A Backend system built with Go that scales a subscription tracking application into separate, independent services. It uses Apache Kafka as a messaging pipeline to send data between services safely without blocking them, and uses Redis to prevent duplicate automated emails and errors when running multiple instances of the server at the same time.
