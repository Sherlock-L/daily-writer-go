// 与当前站点同源（单二进制内嵌服务）
const apiBaseUrl = `${window.location.origin}/api`;

export { apiBaseUrl };

const config = {
    apiBaseUrl,
    getFileName: function (title) {
        const cleanTitle = title.replace(/[\\/:*?"<>|]/g, '-');
        return `${cleanTitle}.txt`;
    },
    parseFileName: function (fileName) {
        return fileName.replace(/\.txt$/, '');
    },
};
