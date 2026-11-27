# music-lib

Go 编写的音乐平台能力库：只提供「搜索 / 歌单 / 专辑 / 排行榜 / 歌词 / 解析 / 下载地址解析」这些后端能力，不含任何 UI。

本仓库是 [guohuiyuan/music-lib](https://github.com/guohuiyuan/music-lib) 的精简分支（`only-qq-netease`）。

## 支持范围

**仅保留两个平台**：

| 平台 | 包名 | 搜索 | 下载 | 歌词 | 歌曲解析 | 歌单搜索 | 歌单推荐 | 歌单歌曲 | 歌单链接解析 | 专辑搜索 | 专辑歌曲 | 专辑链接解析 | 备注 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 网易云音乐 | `netease` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | 支持 FLAC 无损 |
| QQ 音乐 | `qq` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | 支持 FLAC 无损、微信扫码登录 |

个性化 / 登录 / 歌单分类：

| 平台 | 个人歌单 | 扫码登录 | 歌单分类 |
|---|---|---|---|
| 网易云音乐 | ✅ | ✅ | ✅ |
| QQ 音乐 | ✅ | ✅（QQ / 微信） | ✅ |

原先支持的酷狗、酷我、咪咕、千千、汽水音乐、5sing、Jamendo、JOOX、Bilibili、Apple Music、Spotify **已连同实现一起删除**（`kugou`、`kuwo`、`migu`、`qianqian`、`soda`、`fivesing`、`jamendo`、`joox`、`bilibili`、`apple`、`spotify` 这些包已不存在）。

## 使用

```go
import (
    "github.com/guohuiyuan/music-lib/model"
    "github.com/guohuiyuan/music-lib/netease"
    "github.com/guohuiyuan/music-lib/qq"
)

client := qq.New(cookie)
songs, err := client.Search("周杰伦")
```

音质通过 `model.AudioQuality` 指定（`master`、`lossless`、`high`、`standard` 等），各平台支持程度不同。

## 许可

见 [LICENSE](LICENSE)。
