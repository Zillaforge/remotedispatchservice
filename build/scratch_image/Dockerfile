FROM scratch
ADD tmp/RemoteDispatchService /
ADD tmp/link_files/ /
CMD ["./RemoteDispatchService", "-c", "/etc/ASUS/remote-dispatch-service.yaml", "serve"]