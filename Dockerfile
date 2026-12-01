# Use distroless as minimal base image to package the manager binary
# Refer to https://github.com/GoogleContainerTools/distroless for more details
FROM gcr.io/distroless/base-nossl-debian13:debug-nonroot@sha256:4d040a10bd12b8a0a44346381a1cbbedf3965dcda822b0ae4314ce1bf53a2111
COPY licenses/POMERIUM-COMMUNITY-LICENSE-1.0.txt /pomerium/LICENSE
COPY bin/manager /manager
USER 65532:65532

ENTRYPOINT ["/manager"]
