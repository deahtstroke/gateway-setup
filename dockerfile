# The purpose of this dockerfile is to use the Ignition
# image with the specified IGNITION_VERSION as a base layer
# and inject some niceties such as custom env. variables and
# being able to reuse them on other docker compose setups
ARG IGNITION_EDITION=standard
ARG IGNITION_VERSION=latest

# FROM containers.ia.local/development/ignition:main
FROM inductiveautomation/ignition:${IGNITION_VERSION}

# Standard env variables
ENV GATEWAY_ADMIN_USERNAME=ad
ENV GATEWAY_ADMIN_PASSWORD=p
ENV IGNITION_EDITION=${IGNITION_EDITION}
ENV DISABLE_QUICKSTART=true
ENV ACCEPT_IGNITION_EULA="Y"
ENV TZ=America/Los_Angeles

USER root
RUN apt-get update && \
    apt-get upgrade -y && \
    apt-get install -y nginx && \
    apt-get install -y nginx libnginx-mod-stream && \
    rm -rf /var/lib/apt/lists/*

# General GAN settings
ENV GATEWAY_NETWORK_REQUIRESSL=false
ENV GATEWAY_NETWORK_REQUIRETWOWAYAUTH=false
ENV GATEWAY_NETWORK_SECURITYPOLICY=Unrestricted
