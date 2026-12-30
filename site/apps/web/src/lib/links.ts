export const version = "v0.0.1";
export const repository = "https://github.com/bernardofernandezz/mosaic";
export const release = `${repository}/releases/tag/${version}`;

export const onGitHub = (path: string) => `${repository}/blob/main/${path}`;
const file = (name: string) => `${repository}/releases/download/${version}/mosaic-${version}-${name}`;

export const downloads = {
  linux: file("linux-amd64"),
  windows: file("windows-amd64.exe"),
};
