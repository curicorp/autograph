FROM node:24-alpine AS builder

WORKDIR /app

# Copy package files for dependency caching
COPY package.json package-lock.json ./

# Install all dependencies (including devDependencies needed for build)
RUN npm ci --legacy-peer-deps

# Copy config files that Svelte/Vite needs
COPY svelte.config.js vite.config.ts tsconfig.json ./

# Copy source code and static assets
COPY ./src ./src
COPY ./static ./static

# Build the SvelteKit app (this creates the SSR bundle in /app/build)

RUN npm run build

# Production stage
FROM node:24-slim
# FROM gcr.io/distroless/nodejs24-debian12

WORKDIR /app

RUN apt update && apt --no-install-recommends install -y curl

# Copy built app from builder stage, no node modules folder required
COPY --from=builder /app/build ./build

# Expose the port (SvelteKit default is 3000, but configurable)
EXPOSE 3000

# Set production environment
ENV NODE_ENV=production

# Start the Node server
CMD ["build"]
