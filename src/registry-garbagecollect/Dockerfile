#
# MIT License

# Copyright (c) 2026-2027 gounix

# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:

# The above copyright notice and this permission notice shall be included in all
# copies or substantial portions of the Software.

# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.
#

ARG GOVERSION
ARG IMAGE_VERSION

FROM docker.io/library/golang:${GOVERSION}-alpine AS build
ARG GOVERSION
ARG IMAGE_VERSION
WORKDIR /
COPY ./ /

RUN go mod edit -C main -go $GOVERSION
RUN go mod tidy -C main
RUN sed -i s/Development-version/${IMAGE_VERSION}/ /main/garbagecollect.go
RUN sed -i s/Golang-version/${GOVERSION}/ /main/garbagecollect.go

RUN go build -C main -o registry-garbagecollect garbagecollect.go db.go env_garbagecollect.go types.go

FROM docker.io/library/golang:${GOVERSION}-alpine
ARG GOVERSION

COPY --from=build ./main/registry-garbagecollect /registry-garbagecollect

WORKDIR /
CMD [ "/registry-garbagecollect" ]

