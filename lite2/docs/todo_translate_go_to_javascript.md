# Todo: Translate Go to Javascript

按照以下这些要求, 把 go 源代码翻译成 Javascript 的版本:

1. go 源码位于 go.mod 项目根目录下, 模块全名为 "github.com/ak47less/step1go/lite2";

2. 生成的 javascript 代码保存到单个 js 文件中, 位于 "src/port/javascript/lib_step1_lite2.js";

3. 忽略这些包的内容:
 
        "github.com/ak47less/step1go/lite2/src/*"
        "github.com/ak47less/step1go/lite2/ui/*"
        "github.com/ak47less/step1go/lite2/webaudioapi/mock"
        "github.com/ak47less/step1go/lite2/webaudioapi/malgo"
 
4. 直接使用原生的 Web Audio API, 不要添加抽象层;

5. 以 lite2.GetLib() 函数作为整个库的主入口;

6. 库中的所有代码 (原生的 Web Audio API 除外), 包括类型|函数|字段等, 其命名按照以下规则:
        对外的公开项, 按大驼峰命名;
        内部的私有项, 按小驼峰命名;

7. 按照 ES6 模块的形式导出库中的各种组件
