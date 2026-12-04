# Node is the current LTS (the repository's package.json sets the minimum in engines), and vitest the version in its
# package-lock.json. /node_modules links to the global modules, so the tests and vitest.config.ts under /work resolve
# "vitest" by walking up to it, and the image doesn't need the repository's node_modules/.
FROM node:26-slim

RUN npm install --global --no-fund --no-audit vitest@5.1.2 && npm cache clean --force \
    && ln -s /usr/local/lib/node_modules /node_modules
