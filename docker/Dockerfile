#dockawdpoi 
FROM golang:1.22
#installs dependencies 
WORKDIR /app
#sets /app as current working directory (mkdir -p /app, cd /app)
#-p flag will make directory if it doesn't exist 
COPY . .
#copies everything from project directory onto host, can have .dockerignore like git
RUN go build -o server
#executies at build time - compiles into executable named server
EXPOSE 8080
#documents container to expose port 8080
CMD ["./server"]
#runs executable at runtime (inside of /app)

#terminal cmd: docker build -t simple-go-api .
#build: use dockerfile, context to turn into image
#-t to give name, . to send everything in this directory to docker
#docker has to be open when u run

##docker run --rm -p 8080:8080 simple-go-api
#run - start container from image
#--rm to remove container after it stops
#-p to map port 8080 on host to port 8080 in container
#simple-go-api create new container, run default command ./server
