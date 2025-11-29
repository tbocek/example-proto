#!/bin/bash

#docker build . -t ratelimit
#docker run -p8080:8080 ratelimit

oha -n 150 -c 1 http://localhost:8080/hello.html
oha -z 10s -c 10 http://localhost:8080/hello.html