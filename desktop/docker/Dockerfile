FROM scratch
COPY --chmod=0555 sharellm-server-linux-amd64 /sharellm
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/sharellm"]
CMD ["-listen", "0.0.0.0:8080"]
