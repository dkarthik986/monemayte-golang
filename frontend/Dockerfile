# Stage 1: Build the application (for Next.js)
FROM node:20 AS builder
WORKDIR /app
COPY package.json package-lock.json ./
# Install dependencies
RUN npm install
COPY . .
# Run the Next.js/Remix build process
RUN npm run build

# Stage 2: Create the final lightweight runtime image
FROM node:20-slim
WORKDIR /app
# Copy only necessary files from the build stage
COPY --from=builder /app/package.json ./package.json
COPY --from=builder /app/node_modules ./node_modules
# Copy the built assets and server files (often in .next or a similar folder)
COPY --from=builder /app/.next ./.next 
# For static files/public assets
COPY --from=builder /app/public ./public 

# Cloud Run uses the PORT environment variable, which defaults to 8080
EXPOSE 8080 
# Command to start the SSR server
CMD ["npm", "start"]