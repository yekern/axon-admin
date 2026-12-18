/** 附件预览器入参(兼容 attachment 列表项与 ReAssetPicker 素材项) */
export type AttachmentPreviewFile = {
  url: string;
  /** 下载/新窗口打开用的原图地址(默认同 url;图片预览可能传 preview_url) */
  downloadUrl?: string;
  name?: string;
  mime_type?: string;
  size?: number;
};
