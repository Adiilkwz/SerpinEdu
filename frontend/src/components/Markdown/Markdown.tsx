import ReactMarkdown from "react-markdown";
import styles from "./Markdown.module.css";

// Text of a lesson. The author writes Markdown without images (FR-AUT-04); HTML in the text
// is not run. The page already has its h1, so the headings of the text start from h2.
export function Markdown({ children }: { children: string }) {
  return (
    <div className={styles.text}>
      <ReactMarkdown
        skipHtml
        disallowedElements={["img"]}
        components={{
          h1: ({ children }) => <h2>{children}</h2>,
          h2: ({ children }) => <h3>{children}</h3>,
          h3: ({ children }) => <h4>{children}</h4>,
          a: ({ href, children }) => (
            <a href={href} target="_blank" rel="noopener noreferrer nofollow">
              {children}
            </a>
          ),
        }}
      >
        {children}
      </ReactMarkdown>
    </div>
  );
}
