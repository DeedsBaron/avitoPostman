# Use an official Go image as the base image
FROM golang:1.22.2 AS builder

# Set environment variables
ENV NODE_OPTIONS="--max-old-space-size=4096" \
    WAILS_VERSION="latest"

# Install dependencies for Wails and application build
RUN apt-get update && apt-get install -y \
    libgtk-3-0 \
    libwebkit2gtk-4.1-dev \
    build-essential \
    gcc-aarch64-linux-gnu \
    g++ \
    libc6-dev \
    sudo \
    curl \
    git \
    unzip \
    fakeroot \
    dpkg-dev \
    && apt-get clean && rm -rf /var/lib/apt/lists/*

# Install Node.js
RUN curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
    && apt-get install -y nodejs

# Install Wails CLI
RUN go install github.com/wailsapp/wails/v2/cmd/wails@${WAILS_VERSION}

# Set working directory
WORKDIR /app

# Copy application files
COPY . .

ARG SSH_KEY
ARG SSH_PUB_KEY
ARG KNOWN_HOSTS

RUN mkdir -p /root/.ssh && \
    echo "$SSH_KEY" > /root/.ssh/id_rsa && \
    echo "$SSH_PUB_KEY" > /root/.ssh/id_rss.pub && \
    echo "$KNOWN_HOSTS" > /root/.ssh/known_hosts && \
    chmod 600 /root/.ssh/id_rsa && \
    chmod 600 /root/.ssh/id_rss.pub && \
    chmod 600 /root/.ssh/known_hosts

# Install Node.js dependencies
# Navigate to the ./frontend directory and install Node.js dependencies
WORKDIR /app/frontend
RUN npm install

# Build the Wails application
WORKDIR /app
RUN wails build -tags webkit2_41 --platform linux/amd64 -o AvitoPostman

## Package the application into a .deb installer
#RUN mkdir -p /package/DEBIAN && \
#    echo "Package: avito-postman" > /package/DEBIAN/control && \
#    echo "Version: 1.0" >> /package/DEBIAN/control && \
#    echo "Section: base" >> /package/DEBIAN/control && \
#    echo "Priority: optional" >> /package/DEBIAN/control && \
#    echo "Architecture: amd64" >> /package/DEBIAN/control && \
#    echo "Depends: libgtk-3-0, libwebkit2gtk-4.1-0" >> /package/DEBIAN/control && \
#    echo "Maintainer: Egor Ryndya eiryndya@avito.ru" >> /package/DEBIAN/control && \
#    echo "Description: A Wails application built with Go and Node.js" >> /package/DEBIAN/control && \
#    mkdir -p /package/usr/local/bin && \
#    cp /app/build/bin/App /package/usr/local/bin/wails-app && \
#    fakeroot dpkg-deb --build /package /app/wails-app.deb
#
## Final runtime stage
#FROM ubuntu:22.04
#
## Install runtime dependencies
#RUN apt-get update && apt-get install -y \
#    libgtk-3-0-dev \
#    libwebkit2gtk-4.1-0-dev \
#    && apt-get clean && rm -rf /var/lib/apt/lists/*
#
## Set working directory
#WORKDIR /app
#
## Copy the .deb installer from the builder stage
#COPY --from=builder /app/wails-app.deb .

# Default command
CMD ["bash"]
