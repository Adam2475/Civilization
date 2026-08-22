### Important

- remember to update your gitignore with the build files before committing

Advantage to testing with docker:

Environment Consistency: The NGINX instance running on your laptop will work the exact same way when deployed to a remote cloud server.

Easy Networking: A Docker container for NGINX can automatically resolve other containers by their service names on a shared Docker network.

### Running

- docker compose up -d --build

# show running services
docker compose ps

# follow logs for quick errors (ctrl+C to stop)
docker compose logs -f db gateway backend

# check DB health and created tables
docker compose exec db psql -U postgres -d mydb -c "SELECT tablename FROM pg_tables WHERE schemaname='public';"

# if you exposed the DB to host, you can also connect from host:
psql "host=localhost port=5432 user=postgres dbname=mydb password=secret" -c "SELECT count(*) FROM users;"

# test backend API
curl http://localhost:8080/api/users

### Structure

            - Frontend
            |
            - Backend
            |
- Gateway---- Database

### Models

Game -> Map -> Cell -> Entity

Entity (abstract) -------- Buildings
                    |
                    |
                    |------ Villagers
                    |
                    |
                    |------ Resources

### notes

Proxying means: forwarding requests from one server to another

the browser is normally only allowed to call the same origin unless you configure a proxy

Vite can act like a middleman

In this case i will make Vite send request to nginx

-----------------------

Structuring a microservices architecture with NGINX typically involves using NGINX as an API Gateway and a Reverse Proxy. This setup handles incoming client traffic, routes requests to the appropriate microservice, handles load balancing, and manages cross-cutting concerns like SSL termination, rate limiting, and authentication.

Here is a comprehensive guide to structuring this architecture effectively.

Core Architectural Components

To build an NGINX-based microservices architecture, you generally divide your infrastructure into three layers:

    Client Layer: Web browsers, mobile apps, or third-party clients sending requests.

    Edge/Gateway Layer (NGINX): The single entry point into your cluster. It inspects incoming requests and routes them based on paths, subdomains, or headers.

    Service Layer: Internal microservices (e.g., Auth, Users, Products, Orders) running in containers (Docker/Kubernetes) on private networks, inaccessible directly from the outside world.

SSL Termination, Rate Limiting, Auth

my-microservices/
├── docker-compose.yml
├── nginx/
│   └── nginx.conf
├── auth-service/
│   └── Dockerfile
└── order-service/
    └── Dockerfile