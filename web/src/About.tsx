import { ArrowUpRight, Code2, Database, Github, Layers, RefreshCw } from 'lucide-react'
import { format, type Info } from './model'
import './about.css'

const stack = [
  { icon: Layers, title: '网页', tools: 'React · TypeScript · Vite', detail: '在浏览器中保存收藏、筛选预设和屏蔽规则。' },
  { icon: Code2, title: '查询服务', tools: 'Go · Gin · GORM', detail: '处理筛选请求，根据标签向量计算作品相似度。' },
  { icon: Database, title: '数据存储', tools: 'SQLite · JSON', detail: '保存作品信息、多语言标签和标签向量。' },
  { icon: RefreshCw, title: '每日同步', tools: 'Docker Compose · Python · PyTorch', detail: 'Go 定时补采作品，按需生成新标签向量，校验后更新网站。' },
]

export const About = ({ info }: { info?: Info }) => (
  <main className="about">
    <div className="about-heading">
      <img src="/static/mark.svg" alt="" />
      <h1>关于 DLfilter</h1>
    </div>
    <p>按编号、社团或标签筛选 DLsite 作品，也可以从喜欢的作品出发，查找相似作品。</p>
    {info && <p className="about-count">收录 {format(info.length)} 部作品 · 数据更新于 {info.time.slice(0, 10)}</p>}
    <h2>技术栈</h2>
    <div className="about-stack">
      {stack.map(({ icon: Icon, title, tools, detail }) => (
        <section key={title}>
          <h3><Icon aria-hidden="true" />{title}</h3>
          <strong>{tools}</strong>
          <p>{detail}</p>
        </section>
      ))}
    </div>
    <a className="about-source" href="https://github.com/c59z/DLSiteFilter" target="_blank" rel="noopener noreferrer">
      <Github /> 查看 GitHub 仓库 <ArrowUpRight />
    </a>
  </main>
)
