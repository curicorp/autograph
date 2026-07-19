ARG PLAYWRIGHT_VERSION=1.58.2

# Official Playwright image bundles Chromium/Firefox/WebKit and their system deps.
FROM mcr.microsoft.com/playwright:v${PLAYWRIGHT_VERSION}-jammy

WORKDIR /app

# Install npm dependencies first so Docker can cache this layer.
COPY package.json package-lock.json ./
RUN npm ci --legacy-peer-deps

# Make sure the browsers declared in playwright.config.ts are available.
RUN npx playwright install chromium firefox

# Copy the rest of the test suite and project config.
COPY ./tests ./tests

COPY playwright.config.ts .

# Headless/CI defaults. Override PLAYWRIGHT_BASE_URL at run time to point at the
# running frontend (and backend) stack.
ENV CI=true \
    PLAYWRIGHT_BROWSERS_PATH=/ms-playwright

# Default command runs the e2e suite headlessly with a single worker.
ENTRYPOINT ["npm", "run", "test:e2e:ci"]
