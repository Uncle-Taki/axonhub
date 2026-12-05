FROM alpine:3.24.4
WORKDIR /app
COPY --chmod=644 tehran.zone /usr/share/zoneinfo/Asia/Tehran
COPY --chmod=755 app /app/app
USER 65532:65532
ENTRYPOINT ["/app/app"]
