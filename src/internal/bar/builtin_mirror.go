package bar

const BuiltinMirrorBar = `<bar protocol-version="0" version="1.0.0" id="sb-mirror" title="化妆镜"
     category="life" icon="kubai:mirror" platforms="macos" material="glass">
  <permissions>
    <camera-preview />
  </permissions>
  <inputs>
    <input name="mirrorSize" type="select" label="镜面尺寸" default="400x320" help="下次打开菜单栏化妆镜时生效。">
      <option value="340x256" label="340 × 256" />
      <option value="400x320" label="400 × 320" />
      <option value="480x384" label="480 × 384" />
    </input>
  </inputs>
  <script><![CDATA[
    export default {
      render(env) {
        const [title, hint] = ({
          zh: ["化妆镜", "点击菜单栏的镜子图标开启本机相机。关闭面板即停止预览。"],
          ja: ["メイクミラー", "メニューバーの鏡をクリックしてカメラを起動します。閉じると停止します。"],
          ru: ["Зеркало", "Нажмите на зеркало в строке меню, чтобы включить камеру. Закройте панель, чтобы выключить её."]
        })[env.lang] || ["Makeup Mirror", "Click the mirror in the Mac menu bar to start the local camera. Closing the panel stops it."];
        return {
          tray: { icon: "kubai:mirror", iconTemplate: true, tooltip: title },
          panel: h("Column", { preferredWidth: 300, padding: [10, 16, 16, 16], gap: 12, alignItems: "center", fillWidth: true, safeArea: true },
            h("Icon", { name: "kubai:mirror", size: 28 }),
            h("Text", { fontSize: 16, fontWeight: 600, textAlign: "center" }, title),
            h("Text", { fontSize: 13, textColor: "textMuted", textAlign: "center", wrap: true, lineHeight: 1.5 }, hint))
        };
      }
    };
  ]]></script>
</bar>`
