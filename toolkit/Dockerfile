# Use debian-slim as a base
FROM debian:bookworm-slim

ADD git@github.com:deahtstroke/dotfiles.git /root/dotfiles

RUN apt update && apt install -y neovim

WORKDIR /workspace

CMD ["bash"]
