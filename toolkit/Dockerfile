# Use debian-slim as a base
FROM debian:bookworm-slim

ADD git@github.com:deahtstroke/dotfiles.git /root/dotfiles

RUN apt update && apt install -y neovim

RUN mkdir -p /root/.config/nvim

COPY /root/dotfiles/nvim /root/.config/nvim

WORKDIR /workspace

CMD ["bash"]
