FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY --chmod=755 bin/identity-service_linux_${TARGETARCH} /identity-service
ENTRYPOINT ["/identity-service"]
CMD ["help"]
